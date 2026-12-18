package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/doiito/agent_sandbox/internal/sandbox"
)

func executionFixture() (sandbox.CapabilityReport, sandbox.SessionInfo) {
	cap := testCapabilities()
	cap.Features.PauseResume = true
	return cap, sandbox.SessionInfo{ID: strings.Repeat("a", 24), State: "paused", Backend: cap.Backend, ArtifactManifestSHA256: cap.ArtifactManifestSHA256, LeaseRevision: 2}
}

func TestExecutionToolsUseBoundOwnerAndNeverRollbackConfirmedAction(t *testing.T) {
	cap, info := executionFixture()
	var calls []string
	s := mockServer(1, func(r *http.Request) (*http.Response, error) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/capabilities") {
			return reply(sandbox.SessionCapabilityReport{SessionID: info.ID, CapabilityReport: cap}), nil
		}
		if r.Method != "POST" || r.Body != nil {
			t.Error("execution action gained a body", r.Method)
		}
		copy := info
		if strings.HasSuffix(r.URL.Path, "/resume") {
			copy.State = "running"
			copy.LeaseRevision++
		}
		return reply(copy), nil
	})
	for _, name := range []string{"sandbox.session.pause", "sandbox.session.resume"} {
		v := s.callTool(context.Background(), name, rawObject(map[string]any{"session_id": info.ID}), sandbox.CapabilityReport{})
		if v.IsError || v.Rollback != nil {
			t.Fatal("confirmed action was rejected or inverted on lost reply", string(v.Data))
		}
	}
	if len(calls) != 4 || calls[0] != "GET /v2/sessions/"+info.ID+"/capabilities" {
		t.Fatal("new admission was queried", calls)
	}
	if len(executionToolsFor(cap)) != 2 {
		t.Fatal("enabled tools missing")
	}
	cap.Features.PauseResume = false
	if len(executionToolsFor(cap)) != 0 {
		t.Fatal("disabled tools exposed")
	}
}

func TestExecutionToolsRejectMalformedDisabledAndUncertainWithoutReplay(t *testing.T) {
	cap, info := executionFixture()
	for _, mode := range []string{"disabled", "wrong-owner", "wrong-state", "wrong-template", "missing-revision", "lost"} {
		t.Run(mode, func(t *testing.T) {
			var actions int
			s := mockServer(1, func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, "/capabilities") {
					copy := cap
					if mode == "disabled" {
						copy.Features.PauseResume = false
					}
					return reply(sandbox.SessionCapabilityReport{SessionID: info.ID, CapabilityReport: copy}), nil
				}
				actions++
				if mode == "lost" {
					return nil, errors.New("lost reply")
				}
				copy := info
				switch mode {
				case "wrong-owner":
					copy.ID = strings.Repeat("b", 24)
				case "wrong-state":
					copy.State = "running"
				case "wrong-template":
					copy.ArtifactManifestSHA256 = strings.Repeat("c", 64)
				case "missing-revision":
					copy.LeaseRevision = 0
				}
				return reply(copy), nil
			})
			for _, args := range []json.RawMessage{rawObject(map[string]any{"session_id": info.ID, "socket": "/other"}), rawObject(map[string]any{"session_id": "../bad"})} {
				if v := s.callTool(context.Background(), "sandbox.session.pause", args, cap); !v.IsError || actions != 0 {
					t.Fatal("invalid arguments actuated")
				}
			}
			v := s.callTool(context.Background(), "sandbox.session.pause", rawObject(map[string]any{"session_id": info.ID}), cap)
			want := 1
			if mode == "disabled" {
				want = 0
			}
			if !v.IsError || v.Rollback != nil || actions != want {
				t.Fatal("failed action replayed/inverted/accepted", string(v.Data), actions)
			}
		})
	}
}

func TestExecutionToolsRemainListedForRetiredTemplateOwners(t *testing.T) {
	cap, _ := executionFixture()
	catalog := &sandbox.TemplateCatalogReport{Templates: []sandbox.TemplateReport{{ID: "retired", Available: false, Capabilities: cap}}}
	tools := catalogToolsFor(sandbox.CapabilityReport{}, catalog)
	for _, name := range []string{"sandbox.session.pause", "sandbox.session.resume"} {
		if !supported(tools, name) {
			t.Fatal("existing owner control removed with new admission", name)
		}
	}
	if supported(tools, "sandbox.session.create") {
		t.Fatal("retired template admitted new VM")
	}
}

func TestExecutionToolsHaveIndependentBoundedControlLane(t *testing.T) {
	cap, info := executionFixture()
	var actions atomic.Int32
	s := mockServer(1, func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/capabilities") {
			return reply(sandbox.SessionCapabilityReport{SessionID: info.ID, CapabilityReport: cap}), nil
		}
		actions.Add(1)
		return reply(info), nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	writer := &handoffWriter{frames: make(chan []byte, 4), resume: make(chan struct{}, 4), closed: make(chan struct{})}
	c := &connection{server: s, ctx: ctx, cancel: cancel, writer: writer, active: make(map[string]*activeRequest),
		slots: make(chan struct{}, 1), portControls: make(chan struct{}, 2), executionControls: make(chan struct{}, 2),
		pending: make(chan output, 16), writerDone: make(chan struct{})}
	c.slots <- struct{}{}
	c.portControls <- struct{}{}
	c.portControls <- struct{}{}
	go c.writeLoop()
	defer func() { cancel(); _ = writer.Close(); await(t, c.writerDone); c.wg.Wait() }()
	req := request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call", Params: rawObject(map[string]any{
		"_meta": map[string]any{versionKey: ModernVersion, capabilitiesKey: map[string]any{}},
		"name":  "sandbox.session.pause", "arguments": map[string]any{"session_id": info.ID}})}
	encoded, err := json.Marshal(req)
	if err != nil || !c.receive(encoded) {
		t.Fatal("control request not accepted")
	}
	select {
	case frame := <-writer.frames:
		if actions.Load() != 1 || strings.Contains(string(frame), `"error"`) {
			t.Fatal("pause was blocked by work/port slots", string(frame))
		}
		writer.resume <- struct{}{}
	case <-time.After(time.Second):
		t.Fatal("independent control lane did not progress")
	}
	if len(c.slots) != 1 || len(c.portControls) != 2 {
		t.Fatal("execution control consumed unrelated admission")
	}
}
