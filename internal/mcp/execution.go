package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/doiito/agent_sandbox/internal/sandbox"
)

var executionOperations = map[string]bool{"sandbox.session.pause": true, "sandbox.session.resume": true}

func executionCapable(cap sandbox.CapabilityReport) bool {
	return cap.Backend == "firecracker-linux" && cap.ArtifactAuthenticated &&
		digestPattern.MatchString(cap.ArtifactManifestSHA256) && cap.Features.Sessions && cap.Features.PauseResume
}

func executionToolsFor(cap sandbox.CapabilityReport) []tool {
	if !executionCapable(cap) {
		return nil
	}
	return []tool{
		toolDefinition("sandbox.session.pause", "Pause execution of this live VM; TTL and all resource reservations continue. Does not create a durable snapshot. Never retries; query session metadata after uncertainty.", false, map[string]any{"session_id": handleSchema()}, "session_id"),
		toolDefinition("sandbox.session.resume", "Resume execution of the same live VM. Never automatically retries or restores a lost reply; query session metadata after uncertainty.", false, map[string]any{"session_id": handleSchema()}, "session_id"),
	}
}

func (s *Server) callExecutionTool(ctx context.Context, name string, args json.RawMessage) outcome {
	var request struct {
		Session string `json:"session_id"`
	}
	fields, ok := object(args)
	if !executionOperations[name] || !ok || len(fields) != 1 || decodeStrict(args, &request) != nil || !handlePattern.MatchString(request.Session) {
		return invalidArgs()
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cap, err := s.api.ownerCapabilities(ctx, request.Session)
	if err != nil {
		return failure(err)
	}
	if !executionCapable(cap) {
		return toolFailure("unsupported", "live execution control is unavailable for this owned session")
	}
	action := strings.TrimPrefix(name, "sandbox.session.")
	data, err := s.api.call(ctx, "POST", "/v2/sessions/"+request.Session+"/"+action, nil)
	if err != nil {
		return failure(err)
	}
	var info sandbox.SessionInfo
	wanted := "running"
	if action == "pause" {
		wanted = "paused"
	}
	if json.Unmarshal(data, &info) != nil || info.ID != request.Session || info.State != wanted ||
		info.Backend != cap.Backend || info.ArtifactManifestSHA256 != cap.ArtifactManifestSHA256 || info.LeaseRevision == 0 {
		return toolFailure("protocol_error", "execution action returned unbound session metadata")
	}
	// A lost tool reply must not invert an already confirmed execution action.
	return outcome{Data: data}
}
