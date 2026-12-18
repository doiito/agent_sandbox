package sandbox

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func executionRPCListener(t *testing.T, parent context.Context, manager *Manager, options LauncherOptions) (string, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "execution-rpc-")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "launcher.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			conn, err := listener.AcceptUnix()
			if err != nil {
				return
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				handleLauncherConnection(parent, conn, manager, options, slog.New(slog.NewTextHandler(io.Discard, nil)))
			}()
		}
	}()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			_ = listener.Close()
			<-acceptDone
			wg.Wait()
			_ = os.RemoveAll(dir)
		})
	}
	t.Cleanup(stop)
	return socket, stop
}

func TestSessionExecutionRPCRejectsWrongTenantAndDisabledEngineWithoutClosingOwner(t *testing.T) {
	s := executionTestSession(t)
	socket, _ := executionRPCListener(t, context.Background(), s.manager, LauncherOptions{AllowedUID: os.Getuid()})
	h := &LauncherSessionClient{id: s.info.ID, tenant: "tenant-a", socketPath: socket}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, err := h.Pause(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("disabled execution target admitted", err)
	}
	h.tenant = "tenant-b"
	if _, err := h.Resume(context.Background()); !errors.Is(err, ErrSessionClosed) {
		t.Fatal("another tenant controlled owner", err)
	}
	if s.Info().State != "running" || s.closed.Load() || s.manager.Capacity().Active != 1 {
		t.Fatal("rejected independent RPC changed owner")
	}
}

func TestSessionExecutionRPCPausedInfoAndHeartbeatDoNotNeedCommandLock(t *testing.T) {
	s := executionTestSession(t)
	socket, _ := executionRPCListener(t, context.Background(), s.manager, LauncherOptions{AllowedUID: os.Getuid()})
	if _, err := s.changeExecutionState(context.Background(), true, confirmedExecutionControl); err != nil {
		t.Fatal(err)
	}
	h := &LauncherSessionClient{id: s.info.ID, tenant: "tenant-a", socketPath: socket}
	h.mu.Lock()
	defer h.mu.Unlock()
	if info, err := h.Info(context.Background()); err != nil || info.State != "paused" || info.LeaseRevision != s.Info().LeaseRevision {
		t.Fatal("paused host metadata was considered dead", info, err)
	}
	if err := h.Ping(context.Background()); err != nil || s.closed.Load() {
		t.Fatal("paused heartbeat killed session", err)
	}
}

func TestSessionExecutionRPCRequiresAuthenticatedUnixPeer(t *testing.T) {
	s := executionTestSession(t)
	socket, _ := executionRPCListener(t, context.Background(), s.manager, LauncherOptions{AllowedUID: os.Getuid() + 1})
	h := &LauncherSessionClient{id: s.info.ID, tenant: "tenant-a", socketPath: socket}
	if _, err := h.Pause(context.Background()); !errors.Is(err, ErrUnavailable) || s.closed.Load() {
		t.Fatal("wrong Unix peer was admitted or affected owner", err)
	}
}

func TestSessionExecutionRPCStrictControlRequest(t *testing.T) {
	valid := launcherExecutionRequest{Protocol: launcherExecutionProtocol, Operation: "pause", Tenant: "tenant-a",
		SessionID: "0123456789abcdef01234567", Nonce: strings.Repeat("a", 64)}
	if valid.validate() != nil {
		t.Fatal("valid control refused")
	}
	for _, mutate := range []func(*launcherExecutionRequest){
		func(r *launcherExecutionRequest) { r.Operation = "snapshot" },
		func(r *launcherExecutionRequest) { r.Protocol = launcherSessionProtocol },
		func(r *launcherExecutionRequest) { r.Tenant = "../owner" },
		func(r *launcherExecutionRequest) { r.SessionID = "/work/vmm.api" },
		func(r *launcherExecutionRequest) { r.Nonce = "" },
	} {
		r := valid
		mutate(&r)
		if r.validate() == nil {
			t.Fatal("invalid owner/operation accepted")
		}
	}
	body, _ := json.Marshal(valid)
	body = append(body[:len(body)-1], []byte(`,"socket":"/arbitrary/vmm.api"}`)...)
	var r launcherExecutionRequest
	if decodeLauncherFrame(body, &r) == nil {
		t.Fatal("caller supplied arbitrary control target")
	}
}

func TestSessionExecutionRPCResponseIdentityAndOutcomeAreBound(t *testing.T) {
	for _, mode := range []string{"valid", "wrong-nonce", "wrong-session", "wrong-state", "zero-revision", "error-and-info", "unknown-field"} {
		t.Run(mode, func(t *testing.T) {
			dir, err := os.MkdirTemp("/tmp", "execution-peer-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			socket := filepath.Join(dir, "rpc.sock")
			l, err := net.Listen("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			var calls atomic.Int32
			go func() {
				c, err := l.Accept()
				if err != nil {
					return
				}
				defer c.Close()
				calls.Add(1)
				var request launcherExecutionRequest
				if json.NewDecoder(c).Decode(&request) != nil {
					return
				}
				r := launcherExecutionResponse{Protocol: launcherExecutionProtocol, SessionID: request.SessionID, Nonce: request.Nonce,
					Info: &SessionInfo{ID: request.SessionID, State: "paused", LeaseRevision: 2}}
				switch mode {
				case "wrong-nonce":
					r.Nonce = strings.Repeat("0", 64)
				case "wrong-session":
					r.SessionID = strings.Repeat("0", 24)
				case "wrong-state":
					r.Info.State = "running"
				case "zero-revision":
					r.Info.LeaseRevision = 0
				case "error-and-info":
					r.Error, r.Code = "failed", "unavailable"
				}
				if mode == "unknown-field" {
					body, _ := json.Marshal(r)
					_, _ = c.Write(append(body[:len(body)-1], []byte(`,"extra":true}`+"\n")...))
				} else {
					_ = json.NewEncoder(c).Encode(r)
				}
			}()
			h := &LauncherSessionClient{id: "0123456789abcdef01234567", tenant: "tenant-a", socketPath: socket}
			h.mu.Lock()
			defer h.mu.Unlock()
			info, err := h.Pause(context.Background())
			if (err == nil) != (mode == "valid") || calls.Load() != 1 || h.closed.Load() {
				t.Fatal("unbound/ambiguous response accepted, replayed, or closed owner", info, err, calls.Load())
			}
		})
	}
}

func TestSessionExecutionRPCDisconnectClosesOnlyItsOwnConnection(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "execution-cancel-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "rpc.sock")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	entered, disconnected := make(chan struct{}), make(chan struct{})
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		if _, err := r.ReadString('\n'); err != nil {
			return
		}
		close(entered)
		_, _ = io.Copy(io.Discard, r)
		close(disconnected)
	}()
	h := &LauncherSessionClient{id: "0123456789abcdef01234567", tenant: "tenant-a", socketPath: socket}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := h.Pause(ctx); done <- err }()
	<-entered
	cancel()
	select {
	case err := <-done:
		if err == nil || h.closed.Load() {
			t.Fatal("cancelled control claimed success or closed persistent owner", err)
		}
	case <-time.After(time.Second):
		t.Fatal("control did not respect cancellation")
	}
	select {
	case <-disconnected:
	case <-time.After(time.Second):
		t.Fatal("control connection leaked")
	}
}
