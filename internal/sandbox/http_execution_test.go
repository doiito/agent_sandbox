package sandbox

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type executionHTTPFixture struct {
	fakeSessionRunner
	mu      sync.Mutex
	info    SessionInfo
	socket  string
	enabled bool
	retired atomic.Bool
	actions atomic.Int32
	mode    string
	entered chan struct{}
	release chan struct{}
}

func (f *executionHTTPFixture) Capabilities() (CapabilityReport, error) {
	if f.retired.Load() {
		return CapabilityReport{}, ErrUnavailable
	}
	cap, err := f.fakeSessionRunner.Capabilities()
	cap.Features.Sessions, cap.Features.PauseResume = true, f.enabled
	return cap, err
}

func (f *executionHTTPFixture) CreateSession(ctx context.Context, request SessionCreateRequest, tenant string) (*LauncherSessionClient, SessionInfo, error) {
	h, info, err := f.fakeSessionRunner.CreateSession(ctx, request, tenant)
	if err == nil {
		f.mu.Lock()
		f.info = info
		f.mu.Unlock()
		h.socketPath = f.socket
	}
	return h, info, err
}

func newExecutionHTTPFixture(t *testing.T, mode string, enabled bool) (*executionHTTPFixture, http.Handler, *LauncherSessionClient, string) {
	t.Helper()
	f := &executionHTTPFixture{mode: mode, enabled: enabled, fakeSessionRunner: fakeSessionRunner{handles: make(chan *LauncherSessionClient, 1)}}
	dir, err := os.MkdirTemp("/tmp", "execution-http-")
	if err != nil {
		t.Fatal(err)
	}
	f.socket = filepath.Join(dir, "rpc.sock")
	l, err := net.Listen("unix", f.socket)
	if err != nil {
		t.Fatal(err)
	}
	if mode == "barrier" {
		f.entered, f.release = make(chan struct{}), make(chan struct{})
	}
	t.Cleanup(func() { _ = l.Close(); _ = os.RemoveAll(dir) })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				frame, err := bufio.NewReader(c).ReadBytes('\n')
				if err != nil {
					return
				}
				var header struct {
					Protocol string `json:"protocol"`
				}
				_ = json.Unmarshal(frame, &header)
				if header.Protocol == launcherWatchProtocol {
					f.mu.Lock()
					info := f.info
					f.mu.Unlock()
					_ = json.NewEncoder(c).Encode(launcherWatchResponse{Protocol: launcherWatchProtocol, Session: &info})
					return
				}
				var request launcherExecutionRequest
				if decodeLauncherFrame(frame, &request) != nil || request.validate() != nil {
					return
				}
				f.actions.Add(1)
				response := launcherExecutionResponse{Protocol: launcherExecutionProtocol, SessionID: request.SessionID, Nonce: request.Nonce}
				if mode == "transition" {
					response.Error, response.Code = launcherSessionErrorFields(ErrSessionTransition)
				} else {
					f.mu.Lock()
					wanted := "running"
					if request.Operation == "pause" {
						wanted = "paused"
					}
					if f.info.State != wanted {
						f.info.State = wanted
						f.info.LeaseRevision++
					}
					info := f.info
					f.mu.Unlock()
					response.Info = &info
					if mode == "wrong-template" {
						response.Info.ArtifactManifestSHA256 = strings.Repeat("b", 64)
					}
				}
				if mode == "lost" {
					return
				}
				if mode == "barrier" {
					close(f.entered)
					<-f.release
				}
				_ = json.NewEncoder(c).Encode(response)
			}()
		}
	}()
	handler := NewAPIWithAuthenticator(f, sessionAuthForTest(), slog.Default())
	created := sessionHTTPCall(handler, "token-a", "POST", "/v2/sessions", `{"backend":"firecracker-linux","artifact_manifest_sha256":"`+strings.Repeat("a", 64)+`"}`)
	if created.Code != 201 {
		t.Fatal(created.Body.String())
	}
	h := <-f.handles
	t.Cleanup(func() { _ = h.Close() })
	var info SessionInfo
	if json.Unmarshal(created.Body.Bytes(), &info) != nil {
		t.Fatal("invalid create fixture")
	}
	return f, handler, h, "/v2/sessions/" + info.ID
}

func TestSessionExecutionHTTPBoundOwnerAndStrictActions(t *testing.T) {
	f, handler, h, path := newExecutionHTTPFixture(t, "normal", true)
	for _, value := range []struct {
		token, suffix, body string
		status              int
	}{
		{"token-b", "/pause", "", 404}, {"invalid", "/pause", "", 401},
		{"token-a", "/pause?option=1", "", 400}, {"token-a", "/pause?", "", 400},
		{"token-a", "/pause", `{}`, 400}, {"token-a", "/pause", `{"socket":"/other"}`, 400},
	} {
		r := sessionHTTPCall(handler, value.token, "POST", path+value.suffix, value.body)
		if r.Code != value.status {
			t.Fatal(value, r.Code, r.Body.String())
		}
	}
	if f.actions.Load() != 0 {
		t.Fatal("invalid action contacted root")
	}
	f.retired.Store(true) // existing owner must not re-enter new admission
	h.mu.Lock()
	for _, action := range []string{"pause", "pause", "resume"} {
		r := sessionHTTPCall(handler, "token-a", "POST", path+"/"+action, "")
		var info SessionInfo
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &info) != nil {
			t.Fatal(r.Code, r.Body.String())
		}
		wanted, rev := "paused", uint64(2)
		if action == "resume" {
			wanted, rev = "running", 3
		}
		if info.State != wanted || info.LeaseRevision != rev {
			t.Fatal(info)
		}
	}
	h.mu.Unlock()
	if f.actions.Load() != 3 || h.closed.Load() {
		t.Fatal("independent action blocked/replayed/closed owner")
	}
}

func TestSessionExecutionHTTPFeatureOffDoesNotActuate(t *testing.T) {
	f, handler, _, path := newExecutionHTTPFixture(t, "normal", false)
	for _, action := range []string{"pause", "resume"} {
		r := sessionHTTPCall(handler, "token-a", "POST", path+"/"+action, "")
		if r.Code != 501 || !strings.Contains(r.Body.String(), "pause_unsupported") {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	if f.actions.Load() != 0 {
		t.Fatal("disabled capability contacted root")
	}
}

func TestSessionExecutionHTTPLostConfirmationRemainsQueryableWithoutRetry(t *testing.T) {
	f, handler, h, path := newExecutionHTTPFixture(t, "lost", true)
	r := sessionHTTPCall(handler, "token-a", "POST", path+"/pause", "")
	if r.Code != 503 || f.actions.Load() != 1 || h.closed.Load() {
		t.Fatal(r.Code, "lost reply replayed or destroyed known owner")
	}
	r = sessionHTTPCall(handler, "token-a", "GET", path, "")
	var info SessionInfo
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &info) != nil || info.State != "paused" || f.actions.Load() != 1 {
		t.Fatal("confirmed state was not independently queryable", r.Code, r.Body.String())
	}
}

func TestSessionExecutionHTTPTransitionAndWrongTemplateDoNotPublishSuccess(t *testing.T) {
	for _, mode := range []string{"transition", "wrong-template"} {
		t.Run(mode, func(t *testing.T) {
			f, handler, h, path := newExecutionHTTPFixture(t, mode, true)
			r := sessionHTTPCall(handler, "token-a", "POST", path+"/pause", "")
			wanted := 503
			if mode == "transition" {
				wanted = 409
			}
			if r.Code != wanted || f.actions.Load() != 1 || h.closed.Load() {
				t.Fatal(r.Code, r.Body.String())
			}
		})
	}
}

func TestSessionExecutionHTTPCloseDoesNotWaitForControlReply(t *testing.T) {
	f, handler, _, path := newExecutionHTTPFixture(t, "barrier", true)
	done := make(chan int, 1)
	go func() { done <- sessionHTTPCall(handler, "token-a", "POST", path+"/pause", "").Code }()
	<-f.entered
	deleted := make(chan int, 1)
	go func() { deleted <- sessionHTTPCall(handler, "token-a", "DELETE", path, "").Code }()
	select {
	case code := <-deleted:
		close(f.release)
		if code != 204 || <-done != 410 {
			t.Fatal("control held API lifecycle lock or published after close", code)
		}
	case <-time.After(time.Second):
		close(f.release)
		t.Fatal("Close waited for execution RPC")
	}
}

func TestSessionExecutionCapabilityRequiresBoundEngineAndBothOptIns(t *testing.T) {
	config := testConfig()
	config.Backend = "firecracker-linux"
	config.VMExecutionControl = true
	manifest := &SignedArtifactManifest{Backend: config.Backend, Protocol: "osv-sandbox-artifacts/v6", digestSHA256: strings.Repeat("a", 64),
		FirecrackerSHA256: "8227875ceda44177a4d501052dae4a2f9d7837362f5399f02cf0748e68418377", JailerSHA256: "99832d2270741af67ffacd46da716b4b016338541af5a742907ab965b2e9ac9e"}
	if runtime.GOARCH == "arm64" {
		manifest.FirecrackerSHA256 = "f7168507c37b2b047ea2b30433cbe4faa3986c36d1209c046fd1814118ce3d48"
		manifest.JailerSHA256 = "2e5288aebe6537cd77480c2dfa98f453e1d6d68b847aece44a29cce33ed00843"
	}
	for _, mode := range []string{"qualified", "config-off", "backend-off", "wrong-engine", "wrong-backend", "unsigned"} {
		t.Run(mode, func(t *testing.T) {
			cfg, mf := config, *manifest
			backend := FirecrackerLinuxBackend{ExecutionControl: true}
			switch mode {
			case "config-off":
				cfg.VMExecutionControl = false
			case "backend-off":
				backend.ExecutionControl = false
			case "wrong-engine":
				mf.JailerSHA256 = strings.Repeat("0", 64)
			case "wrong-backend":
				mf.Backend = "firecracker-osv"
			}
			m := &Manager{config: cfg, backend: backend, manifest: &mf}
			if mode == "unsigned" {
				m.manifest = nil
			}
			cap, err := m.Capabilities()
			want := mode == "qualified"
			if err != nil || cap.Features.PauseResume != want || slices.Contains(cap.Methods, "POST /v2/sessions/{id}/pause") != want {
				t.Fatal(mode, cap.Features.PauseResume, err)
			}
		})
	}
}
