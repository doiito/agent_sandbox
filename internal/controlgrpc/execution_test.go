package controlgrpc

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	controlv1 "github.com/doiito/agent_sandbox/api/control/v1"
	"github.com/doiito/agent_sandbox/internal/sandbox"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestBridgeExecutionActionsNativeProtobufAndNoAutomaticRetry(t *testing.T) {
	var calls atomic.Int32
	var mode atomic.Int32
	policy := `{"methodConfig":[{"name":[{"service":"sandbox.control.v1.Control"}],"retryPolicy":{"maxAttempts":3,"initialBackoff":"0.001s","maxBackoff":"0.005s","backoffMultiplier":1,"retryableStatusCodes":["UNAVAILABLE"]}}]}`
	_, conn, _ := bridgeForTest(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "POST" || r.URL.RawQuery != "" || r.URL.Path != "/v2/sessions/"+fixtureID+"/pause" && r.URL.Path != "/v2/sessions/"+fixtureID+"/resume" {
			t.Error("execution path conversion changed", r.Method, r.URL.Path)
		}
		if r.Body != nil {
			body, err := io.ReadAll(r.Body)
			if err != nil || len(body) != 0 {
				t.Error("execution action gained a request body", string(body), err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if mode.Load() != 0 {
			number, code := 503, "unavailable"
			if mode.Load() == 1 {
				number, code = 409, "session_transition"
			}
			if mode.Load() == 2 {
				number, code = 501, "pause_unsupported"
			}
			w.WriteHeader(number)
			_ = json.NewEncoder(w).Encode(sandbox.APIErrorResponse{Code: code, Error: "private execution diagnostics"})
			return
		}
		state, revision := "paused", uint64(2)
		if strings.HasSuffix(r.URL.Path, "/resume") {
			state, revision = "running", 3
		}
		now := time.Now().UTC()
		_ = json.NewEncoder(w).Encode(sandbox.SessionInfo{ID: fixtureID, State: state, LeaseRevision: revision, Backend: "firecracker-linux", ArtifactManifestSHA256: strings.Repeat("c", 64), CreatedAt: now, ExpiresAt: now.Add(time.Minute), MaxExpiresAt: now.Add(2 * time.Minute), MemoryMiB: 128, VCPUs: 1, GuestProtocol: "fc-agent/v2"})
	}), grpc.WithDefaultServiceConfig(policy))
	client := controlv1.NewControlClient(conn)
	ctx, cancel := authContext(t)
	defer cancel()
	paused, err := client.PauseSession(ctx, &controlv1.PauseSessionRequest{Id: proto.String(fixtureID)})
	if err != nil || paused.GetState() != "paused" || paused.GetLeaseRevision() != 2 || paused.GetId() != fixtureID {
		t.Fatal(paused, err)
	}
	resumed, err := client.ResumeSession(ctx, &controlv1.ResumeSessionRequest{Id: proto.String(fixtureID)})
	if err != nil || resumed.GetState() != "running" || resumed.GetLeaseRevision() != 3 {
		t.Fatal(resumed, err)
	}
	before := calls.Load()
	if _, err := client.PauseSession(ctx, &controlv1.PauseSessionRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("missing owner accepted", err)
	}
	if _, err := client.ResumeSession(context.Background(), &controlv1.ResumeSessionRequest{Id: proto.String(fixtureID)}); status.Code(err) != codes.Unauthenticated {
		t.Fatal("unauthenticated action admitted", err)
	}
	if calls.Load() != before {
		t.Fatal("invalid/unauthenticated action reached HTTP")
	}
	for _, row := range []struct {
		mode int32
		code codes.Code
	}{{1, codes.FailedPrecondition}, {2, codes.Unimplemented}, {3, codes.Unavailable}} {
		mode.Store(row.mode)
		before = calls.Load()
		_, err := client.PauseSession(ctx, &controlv1.PauseSessionRequest{Id: proto.String(fixtureID)})
		if status.Code(err) != row.code || calls.Load() != before+1 || strings.Contains(err.Error(), "private execution") {
			t.Fatal("action error/privacy/retry changed", err, calls.Load()-before)
		}
	}
}
