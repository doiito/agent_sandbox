package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testVMControlID = "job-0123456789abcdef01234567-1"

func vmControlTestInfo(state string) []byte {
	data, _ := json.Marshal(map[string]string{"app_name": "Firecracker", "id": testVMControlID, "state": state, "vmm_version": "1.16.2"})
	return data
}

func vmControlTestPeer(t *testing.T, long bool, handler http.Handler) (string, *http.Server) {
	t.Helper()
	directory := t.TempDir()
	if long {
		directory = filepath.Join(directory, strings.Repeat("long-jail-directory-", 8))
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	parent, err := os.Open(directory)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", fmt.Sprintf("/proc/self/fd/%d/vmm.api", parent.Fd()))
	if err != nil {
		parent.Close()
		t.Fatal(err)
	}
	server := &http.Server{Handler: handler}
	done := make(chan struct{})
	go func() { defer close(done); _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close(); <-done; _ = parent.Close() })
	return filepath.Join(directory, "vmm.api"), server
}

func vmControlForTest(t *testing.T, socket string, verify func() error) firecrackerVMControl {
	t.Helper()
	control, err := newFirecrackerVMControl(socket, testVMControlID, "1.16.2", os.Getpid(), uint32(os.Getuid()), verify)
	if err != nil {
		t.Fatal(err)
	}
	return control
}

func TestVMMControlUnixPauseResumeAndIdempotence(t *testing.T) {
	var mu sync.Mutex
	state, patches := "Running", 0
	socket, _ := vmControlTestPeer(t, true, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodGet && r.URL.Path == "/" {
			_, _ = w.Write(vmControlTestInfo(state))
			return
		}
		if r.Method != http.MethodPatch || r.URL.Path != "/vm" {
			t.Error("unexpected management request", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		data, _ := io.ReadAll(r.Body)
		switch string(data) {
		case `{"state":"Paused"}`:
			state = "Paused"
		case `{"state":"Resumed"}`:
			state = "Running"
		default:
			t.Error("unexpected execution action")
			w.WriteHeader(400)
			return
		}
		patches++
		w.WriteHeader(204)
	}))
	control := vmControlForTest(t, socket, func() error { return nil })
	for _, paused := range []bool{true, true, false, false} {
		if _, err := control.setPaused(context.Background(), paused); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if patches != 2 || state != "Running" {
		t.Fatal("idempotent control repeated a mutation", patches, state)
	}
}

func TestVMMControlWaitsForInstanceConfirmationWithoutPatchReplay(t *testing.T) {
	patches, reads := 0, 0
	control := firecrackerVMControl{instanceID: testVMControlID, version: "1.16.2", verify: func() error { return nil }}
	control.request = func(_ context.Context, method, _ string, _ []byte) (vmmExecutionResponse, error) {
		if method == http.MethodPatch {
			patches++
			return vmmExecutionResponse{status: 204, attempted: true}, nil
		}
		reads++
		state := "Running"
		if reads == 4 {
			state = "Paused"
		}
		return vmmExecutionResponse{status: 200, body: vmControlTestInfo(state)}, nil
	}
	if attempted, err := control.setPaused(context.Background(), true); !attempted || err != nil || patches != 1 || reads != 4 {
		t.Fatal("missing post-PATCH confirmation or repeated mutation", attempted, err, patches, reads)
	}
}

func TestVMMControlRejectsInvalidInstanceBeforeMutation(t *testing.T) {
	valid := string(vmControlTestInfo("Running"))
	cases := map[string]string{
		"wrong-instance": strings.ReplaceAll(valid, testVMControlID, "another-instance"),
		"old-version":    strings.ReplaceAll(valid, "1.16.2", "1.16.1"),
		"wrong-app":      strings.ReplaceAll(valid, "Firecracker", "another-app"),
		"unstarted":      strings.ReplaceAll(valid, "Running", "Not started"),
		"missing":        `{}`,
		"trailing":       valid + `{}`,
		"malformed":      `{`,
		"oversized":      strings.Repeat(" ", vmmExecutionBodyLimit+1),
		"unknown-field":  strings.TrimSuffix(valid, "}") + `,"unknown":1}`,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			requests := 0
			control := firecrackerVMControl{instanceID: testVMControlID, version: "1.16.2", verify: func() error { return nil }}
			control.request = func(_ context.Context, method, _ string, _ []byte) (vmmExecutionResponse, error) {
				requests++
				if method != http.MethodGet {
					t.Fatal("invalid instance received a mutation")
				}
				return vmmExecutionResponse{status: 200, body: []byte(data)}, nil
			}
			if attempted, err := control.setPaused(context.Background(), true); attempted || err == nil || requests != 1 {
				t.Fatal(attempted, err, requests)
			}
		})
	}
}

func TestVMMControlOwnerChangeBeforeOrAfterPatch(t *testing.T) {
	for _, failAt := range []int{1, 2, 3, 4} {
		checks, patches := 0, 0
		control := firecrackerVMControl{instanceID: testVMControlID, version: "1.16.2"}
		control.verify = func() error {
			checks++
			if checks == failAt {
				return errors.New("owner generation changed")
			}
			return nil
		}
		control.request = func(_ context.Context, method, _ string, _ []byte) (vmmExecutionResponse, error) {
			if method == http.MethodPatch {
				patches++
				return vmmExecutionResponse{status: 204, attempted: true}, nil
			}
			state := "Running"
			if patches > 0 {
				state = "Paused"
			}
			return vmmExecutionResponse{status: 200, body: vmControlTestInfo(state)}, nil
		}
		attempted, err := control.setPaused(context.Background(), true)
		if err == nil || attempted != (failAt > 2) || patches > 1 {
			t.Fatal("owner change was acknowledged, mutated or blindly reversed", failAt, attempted, err, patches)
		}
	}
}

func TestVMMControlCancellationDuringOwnerCheckCannotActuate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := 0
	control := firecrackerVMControl{instanceID: testVMControlID, version: "1.16.2",
		verify: func() error { cancel(); return nil },
		request: func(context.Context, string, string, []byte) (vmmExecutionResponse, error) {
			requests++
			return vmmExecutionResponse{}, nil
		}}
	if attempted, err := control.setPaused(ctx, true); attempted || !errors.Is(err, context.Canceled) || requests != 0 {
		t.Fatal(attempted, err, requests)
	}
}

func TestVMMControlUnknownPatchOutcomeIsNeverRetriedOrReversed(t *testing.T) {
	for _, acknowledged := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		patches := 0
		control := firecrackerVMControl{instanceID: testVMControlID, version: "1.16.2", verify: func() error { return nil }}
		control.request = func(_ context.Context, method, _ string, _ []byte) (vmmExecutionResponse, error) {
			if method == http.MethodGet {
				return vmmExecutionResponse{status: 200, body: vmControlTestInfo("Running")}, nil
			}
			patches++
			cancel()
			if acknowledged {
				return vmmExecutionResponse{status: 204, attempted: true}, nil
			}
			return vmmExecutionResponse{attempted: true}, context.Canceled
		}
		attempted, err := control.setPaused(ctx, true)
		cancel()
		if !attempted || !errors.Is(err, context.Canceled) || patches != 1 {
			t.Fatal("unknown outcome caused a second mutation", attempted, err, patches)
		}
	}
}

func TestVMMControlUnixRejectsWrongPeerBeforeSendingHTTP(t *testing.T) {
	var requests atomic.Int32
	socket, _ := vmControlTestPeer(t, false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	for _, wrongPID := range []bool{true, false} {
		peer := vmmExecutionPeer{socket: socket, pid: os.Getpid(), uid: uint32(os.Getuid()), verify: func() error { return nil }}
		if wrongPID {
			peer.pid++
		} else {
			peer.uid ^= 1
		}
		response, err := peer.request(context.Background(), http.MethodPatch, "/vm", []byte(`{"state":"Paused"}`))
		if err == nil || response.attempted {
			t.Fatal("wrong Unix peer received a mutation", response.attempted, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("sent HTTP bytes to the wrong peer")
	}
}

func TestVMMControlUnixRejectsControlAndDirectoryLinks(t *testing.T) {
	var requests atomic.Int32
	socket, _ := vmControlTestPeer(t, false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	for _, parentLink := range []bool{false, true} {
		directory := t.TempDir()
		target := filepath.Join(directory, "vmm.api")
		if parentLink {
			target = filepath.Join(directory, "jail", "vmm.api")
			if err := os.Symlink(filepath.Dir(socket), filepath.Dir(target)); err != nil {
				t.Fatal(err)
			}
		} else if err := os.Symlink(socket, target); err != nil {
			t.Fatal(err)
		}
		control := vmControlForTest(t, target, func() error { return nil })
		if attempted, err := control.setPaused(context.Background(), true); attempted || err == nil {
			t.Fatal("followed a management link", attempted, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("management link caused HTTP traffic")
	}
}

func TestVMMControlUnixRejectsOversizedHeadersAndBody(t *testing.T) {
	for _, header := range []bool{true, false} {
		socket, _ := vmControlTestPeer(t, false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if header {
				w.Header().Set("X-Padding", strings.Repeat("x", vmmExecutionResponseLimit+1))
				_, _ = w.Write(vmControlTestInfo("Running"))
			} else {
				w.Header().Set("Content-Length", "8192")
				_, _ = w.Write([]byte(strings.Repeat("x", 8192)))
			}
		}))
		control := vmControlForTest(t, socket, func() error { return nil })
		if attempted, err := control.setPaused(context.Background(), true); attempted || err == nil {
			t.Fatal("unbounded response was accepted", attempted, err)
		}
	}
}

func TestVMMControlUnixCancellationAfterPatchClosesConnection(t *testing.T) {
	patchSeen := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	socket, _ := vmControlTestPeer(t, false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(vmControlTestInfo("Running"))
			return
		}
		_, _ = io.ReadAll(r.Body)
		close(patchSeen)
		<-release
	}))
	control := vmControlForTest(t, socket, func() error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type outcome struct {
		attempted bool
		err       error
	}
	done := make(chan outcome, 1)
	go func() { attempted, err := control.setPaused(ctx, true); done <- outcome{attempted, err} }()
	select {
	case <-patchSeen:
	case <-time.After(time.Second):
		t.Fatal("mutation was never received")
	}
	cancel()
	select {
	case result := <-done:
		if !result.attempted || !errors.Is(result.err, context.Canceled) {
			t.Fatal("lost write outcome or cancellation", result)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled Unix HTTP read did not terminate")
	}
}
