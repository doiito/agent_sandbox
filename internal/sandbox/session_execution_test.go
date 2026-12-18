package sandbox

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func executionTestSession(t *testing.T) *Session {
	t.Helper()
	m, pool := fakeWarmManager(t, 1)
	startFakeWarmPool(t, m)
	lease := acquireFake(t, pool, 128, "0123456789abcdef01234567")
	ctx, cancel := context.WithCancel(lease.instance.ctx)
	s := &Session{manager: m, instance: lease.instance, active: lease.active, ctx: ctx, cancel: cancel,
		workdir: lease.instance.workdir, info: SessionInfo{ID: "0123456789abcdef01234567", State: "running"}}
	if err := m.registerOwnedSession(s, "tenant-a"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s.startLeaseWatch(now.Add(10*time.Second), now.Add(20*time.Second))
	t.Cleanup(func() { cancel(); _ = s.Close() })
	return s
}

func confirmedExecutionControl(context.Context, bool) (bool, error) { return true, nil }

func TestSessionExecutionPauseRetainsOwnerCapacityAndRevision(t *testing.T) {
	s := executionTestSession(t)
	before := s.Info()
	pid := s.instance.command.Process.Pid
	s.opMu.Lock() // an existing long command must not block execution control
	defer s.opMu.Unlock()
	info, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl)
	if err != nil || info.State != "paused" || info.LeaseRevision != before.LeaseRevision+1 || !info.ExpiresAt.Equal(before.ExpiresAt) {
		t.Fatal(info, err)
	}
	if s.manager.Capacity().Active != 1 || s.manager.Capacity().Instances != 1 || s.instance.command.Process.Pid != pid {
		t.Fatal("execution pause released/replaced the original owner")
	}
	if _, err := s.manager.capacity.reserveActive(); !errors.Is(err, ErrBusy) {
		t.Fatal("paused active reservation became available", err)
	}
	info, err = s.changeExecutionState(context.Background(), true, func(context.Context, bool) (bool, error) { return false, nil })
	if err != nil || info.LeaseRevision != before.LeaseRevision+1 {
		t.Fatal("idempotent confirmation changed revision", info, err)
	}
	info, err = s.SetTimeout(1000)
	if err != nil || info.State != "paused" || info.LeaseRevision != before.LeaseRevision+2 {
		t.Fatal("paused renewal failed", info, err)
	}
	info, err = s.changeExecutionState(context.Background(), false, confirmedExecutionControl)
	if err != nil || info.State != "running" || info.LeaseRevision != before.LeaseRevision+3 {
		t.Fatal(info, err)
	}
}

func TestSessionExecutionMaintenanceDrainsWithoutBlockingMetadataOrRenewal(t *testing.T) {
	s := executionTestSession(t)
	finish, err := s.beginGuestMaintenance()
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	done := make(chan error, 1)
	go func() {
		_, err := s.changeExecutionState(context.Background(), true, func(context.Context, bool) (bool, error) { calls.Add(1); return true, nil })
		done <- err
	}()
	waitWarm(t, func() bool { return errors.Is(s.admitGuestExecution(), ErrSessionTransition) })
	if calls.Load() != 0 || s.Info().State != "running" {
		t.Fatal("transition published or actuated before maintenance drained")
	}
	if _, err := s.changeExecutionState(context.Background(), false, confirmedExecutionControl); !errors.Is(err, ErrSessionTransition) {
		t.Fatal("concurrent transition admitted", err)
	}
	if _, err := s.beginGuestMaintenance(); !errors.Is(err, ErrSessionTransition) {
		t.Fatal("new maintenance crossed the transition barrier", err)
	}
	renewal, err := s.SetTimeout(2000)
	if err != nil {
		t.Fatal("control blocked lease renewal", err)
	}
	finish()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("maintenance exit did not wake transition")
	}
	info := s.Info()
	if calls.Load() != 1 || info.State != "paused" || !info.ExpiresAt.Equal(renewal.ExpiresAt) || info.LeaseRevision != renewal.LeaseRevision+1 {
		t.Fatal("state commit lost concurrent renewal", info)
	}
}

func TestSessionExecutionMaintenanceCancellationDoesNotActuate(t *testing.T) {
	s := executionTestSession(t)
	finish, _ := s.beginGuestMaintenance()
	defer finish()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := s.changeExecutionState(ctx, true, func(context.Context, bool) (bool, error) {
			t.Error("VMM contacted before maintenance drained")
			return true, nil
		})
		done <- err
	}()
	waitWarm(t, func() bool { return errors.Is(s.admitGuestExecution(), ErrSessionTransition) })
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if s.Info().State != "running" || s.admitGuestExecution() != nil || s.manager.Capacity().Active != 1 {
		t.Fatal("cancelled pre-write transition changed session")
	}
}

func TestSessionExecutionExpiryInterruptsMaintenanceBeforeActuation(t *testing.T) {
	s := executionTestSession(t)
	finish, _ := s.beginGuestMaintenance()
	defer finish()
	s.lifecycleMu.Lock()
	s.leaseDeadline = time.Now().Add(100 * time.Millisecond)
	s.leaseTimer.Reset(time.Until(s.leaseDeadline))
	s.lifecycleMu.Unlock()
	var calls atomic.Int32
	_, err := s.changeExecutionState(context.Background(), true, func(context.Context, bool) (bool, error) { calls.Add(1); return true, nil })
	if err == nil || calls.Load() != 0 {
		t.Fatal("expired maintenance barrier contacted VMM", err)
	}
	waitWarm(t, func() bool { return s.Info().State == "closed" && s.manager.Capacity().Active == 0 })
}

func TestSessionExecutionPreWriteFailurePreservesConfirmedState(t *testing.T) {
	s := executionTestSession(t)
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	before := s.Info()
	failure := errors.New("owner verification refused before PATCH")
	if _, err := s.changeExecutionState(context.Background(), false, func(context.Context, bool) (bool, error) { return false, failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if info := s.Info(); info.State != "paused" || info.LeaseRevision != before.LeaseRevision || s.closed.Load() {
		t.Fatal("pre-write failure changed known state", info)
	}
}

func TestSessionExecutionPostWriteFailureReclaimsWithoutInverse(t *testing.T) {
	s := executionTestSession(t)
	var calls int
	pid := s.instance.command.Process.Pid
	_, err := s.changeExecutionState(context.Background(), true, func(context.Context, bool) (bool, error) {
		calls++
		return true, io.ErrUnexpectedEOF
	})
	if !errors.Is(err, ErrUnavailable) || calls != 1 || s.Info().State != "closed" || s.manager.Capacity().Active != 0 {
		t.Fatal("unknown outcome was exposed or replayed", err, calls, s.Info())
	}
	if _, _, err := readProcessStat(pid); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unknown-outcome owner was not reaped", err)
	}
}

func TestSessionExecutionCloseWinsAgainstInFlightConfirmation(t *testing.T) {
	s := executionTestSession(t)
	entered, exited := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := s.changeExecutionState(context.Background(), true, func(ctx context.Context, _ bool) (bool, error) {
			close(entered)
			<-ctx.Done()
			close(exited)
			return true, nil // a late success must not resurrect a closed owner
		})
		done <- err
	}()
	<-entered
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil || s.Info().State != "closed" || s.manager.Capacity().Active != 0 {
			t.Fatal("late confirmation revived session", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Close waited for the transition")
	}
	<-exited
}

func TestSessionExecutionPausedTTLAndHardLifetimeRemainEnforced(t *testing.T) {
	s := executionTestSession(t)
	s.lifecycleMu.Lock()
	s.leaseDeadline = time.Now().Add(100 * time.Millisecond)
	s.hardDeadline = time.Now().Add(500 * time.Millisecond)
	s.leaseTimer.Reset(time.Until(s.leaseDeadline))
	s.lifecycleMu.Unlock()
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetTimeout(1000); !errors.Is(err, ErrTimeoutBeyondLifetime) {
		t.Fatal("paused renewal exceeded hard lifetime", err)
	}
	waitWarm(t, func() bool { return s.closed.Load() && s.manager.Capacity().Active == 0 })
	if _, err := s.SetTimeout(1000); !errors.Is(err, ErrSessionClosed) {
		t.Fatal("expired paused owner revived", err)
	}
	var calls int
	if _, err := s.changeExecutionState(context.Background(), false, func(context.Context, bool) (bool, error) { calls++; return true, nil }); !errors.Is(err, ErrSessionClosed) || calls != 0 {
		t.Fatal("expired paused owner resumed", err, calls)
	}
}

func TestSessionExecutionIdlePausedCloseSkipsGuestShutdown(t *testing.T) {
	s := executionTestSession(t)
	work, err := os.MkdirTemp("/tmp", "paused-close-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	s.workdir = work
	s.backend = FirecrackerLinuxBackend{Path: "/engine/firecracker", Guest: LinuxGuestConfig{VsockPort: 5000}}
	socket, err := s.backend.vsockPath(work)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	var contacted atomic.Bool
	go func() {
		c, err := listener.Accept()
		if err == nil {
			contacted.Store(true)
			defer c.Close()
			_, _ = io.Copy(io.Discard, c)
		}
	}()
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if contacted.Load() || time.Since(started) > time.Second || s.manager.Capacity().Active != 0 {
		t.Fatal("idle paused close waited for guest or retained capacity")
	}
}

func TestSessionExecutionGuestGatesPreserveLocalCommandJournal(t *testing.T) {
	s := executionTestSession(t)
	id := "fedcba9876543210fedcba98"
	r := &commandRecord{info: SessionCommandInfo{ID: id, SessionID: s.info.ID, State: "running", InteractiveStdin: true},
		cancel: make(chan struct{}), input: make(chan linuxCommandInput, 1)}
	s.commands, s.commandOrder = map[string]*commandRecord{id: r}, []string{id}
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	for name, operation := range map[string]func() error{
		"run":     func() error { _, err := s.Run(context.Background(), SessionCommandRequest{}); return err },
		"command": func() error { _, err := s.StartCommand(SessionCommandRequest{}); return err },
		"file":    func() error { _, err := s.File(context.Background(), SessionFileRequest{}); return err },
		"code":    func() error { _, err := s.Code(context.Background(), CodeCommand{}); return err },
		"artifact": func() error {
			_, err := s.CreateArtifact(context.Background(), SessionArtifactCreateRequest{})
			return err
		},
		"watch":  func() error { _, err := s.StartFileWatch(context.Background(), SessionWatchRequest{}); return err },
		"port":   func() error { _, err := s.openSessionPort(context.Background(), SessionPortRequest{}, nil); return err },
		"cancel": func() error { _, err := s.CancelCommand(id); return err },
		"stdin": func() error {
			_, err := s.SubmitCommandInput(id, SessionCommandInputRequest{DataBase64: base64.StdEncoding.EncodeToString([]byte("go\n"))})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := operation(); !errors.Is(err, ErrSessionPaused) {
				t.Fatal("paused guest operation was not rejected at admission", err)
			}
		})
	}
	if r.cancelled || len(r.inputReceipts) != 0 || len(r.input) != 0 || s.closed.Load() {
		t.Fatal("paused input/cancel mutated command journal")
	}
	if page, err := s.PollCommand(id, 0); err != nil || page.Info.State != "running" || len(s.ListCommands()) != 1 {
		t.Fatal("paused local command query unavailable", err)
	}
}

func TestSessionExecutionPausedPortReconciliationRetainsCapacityUntilRealAck(t *testing.T) {
	var controls atomic.Int32
	s, tenant := portTestSession(t, 1, func(c net.Conn, reader *bufio.Reader, r linuxPortRequest) {
		if r.Operation == "open" {
			if writePortBytes(c, testPortJSON(testPortReply(r))) == nil {
				_, _ = io.Copy(io.Discard, reader)
			}
			return
		}
		controls.Add(1)
		sendPortControlInfo(c, r, "cancelled")
	})
	request := portOpenRequest(1)
	p, err := s.openSessionPort(context.Background(), request, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	if _, err := s.sessionPortControl(context.Background(), request.ID, request.Port, "cancel"); !errors.Is(err, ErrSessionPaused) {
		t.Fatal("paused cancel fabricated guest proof", err)
	}
	p.Close()
	time.Sleep(2100 * time.Millisecond) // exceed the former cleanup deadline
	if s.closed.Load() || len(tenant.portSem) != 1 || controls.Load() != 0 {
		t.Fatal("paused cleanup killed VM, contacted guest or released capacity")
	}
	if _, err := s.changeExecutionState(context.Background(), false, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	waitWarm(t, func() bool { return len(tenant.portSem) == 0 })
	if controls.Load() != 1 || s.closed.Load() {
		t.Fatal("resume did not reconcile exactly one terminal cancellation")
	}
}

func TestSessionExecutionPausedWatchQueriesAndLocalStopRemainAvailable(t *testing.T) {
	peerClosed := make(chan struct{})
	s := directoryWatchSession(t, func(c net.Conn, reader *bufio.Reader, request linuxWatchRequest) {
		sendWatchFrame(c, watchFrame(request, "ready", nil))
		sendWatchFrame(c, watchFrame(request, "event", &SessionWatchEvent{Sequence: 1, Name: "before-pause", Type: "write"}))
		_, _ = io.Copy(io.Discard, reader)
		close(peerClosed)
	})
	watch, err := s.StartFileWatch(context.Background(), SessionWatchRequest{Path: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	waitWarm(t, func() bool {
		page, err := s.PollFileWatch(watch.ID, 0)
		return err == nil && len(page.Events) == 1
	})
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	if page, err := s.PollFileWatch(watch.ID, 0); err != nil || len(page.Events) != 1 || len(s.ListFileWatches()) != 1 {
		t.Fatal("paused watcher journal unavailable", page, err)
	}
	if stopped, err := s.StopFileWatch(watch.ID); err != nil || !stopped {
		t.Fatal("paused watcher local stop waited for guest", stopped, err)
	}
	select {
	case <-peerClosed:
	case <-time.After(time.Second):
		t.Fatal("paused watcher local transport remained")
	}
	if s.closed.Load() {
		t.Fatal("local watcher stop closed paused session")
	}
}

func TestSessionExecutionMetadataRevisionPreventsStateAndTTLRegression(t *testing.T) {
	now := time.Now()
	a := &apiSession{info: SessionInfo{State: "running", LeaseRevision: 1, ExpiresAt: now.Add(time.Second)}}
	paused := SessionInfo{State: "paused", LeaseRevision: 2, ExpiresAt: now.Add(2 * time.Second), RemainingTTLMS: 2000}
	renewed := paused
	renewed.LeaseRevision, renewed.ExpiresAt, renewed.RemainingTTLMS = 3, now.Add(4*time.Second), 4000
	a.mu.Lock()
	a.updateInfoLocked(renewed)
	a.updateInfoLocked(paused)
	a.updateInfoLocked(SessionInfo{State: "running", LeaseRevision: 1, ExpiresAt: now.Add(time.Second)})
	if a.info.State != "paused" || a.info.LeaseRevision != 3 || !a.info.ExpiresAt.Equal(renewed.ExpiresAt) {
		t.Fatal("late response regressed metadata", a.info)
	}
	resumed := renewed
	resumed.State, resumed.LeaseRevision = "running", 4
	a.updateInfoLocked(resumed)
	a.updateInfoLocked(renewed)
	a.mu.Unlock()
	if a.info.State != "running" || a.info.LeaseRevision != 4 {
		t.Fatal("late paused response overwrote resume")
	}
}

func TestSessionExecutionErrorsSurviveLauncherAndHTTP(t *testing.T) {
	for _, err := range []error{ErrSessionPaused, ErrSessionTransition} {
		message, code := launcherSessionErrorFields(err)
		if got := launcherSessionError(launcherSessionResponse{Error: message, Code: code}); !errors.Is(got, err) {
			t.Fatal("launcher lost typed execution error", got)
		}
		for name, write := range map[string]func(*httptest.ResponseRecorder){
			"session": func(w *httptest.ResponseRecorder) { writeSessionError(w, err) },
			"port":    func(w *httptest.ResponseRecorder) { writePortError(w, portRPCError(err)) },
			"code":    func(w *httptest.ResponseRecorder) { writeCodeError(w, codeError(err)) },
		} {
			t.Run(code+"/"+name, func(t *testing.T) {
				w := httptest.NewRecorder()
				write(w)
				var body APIErrorResponse
				if json.Unmarshal(w.Body.Bytes(), &body) != nil || w.Code != 409 || body.Code != portRPCError(err).Code {
					t.Fatal(w.Code, w.Body.String())
				}
			})
		}
	}
}
