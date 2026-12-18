package sandbox

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"syscall"
	"time"
)

const launcherExecutionProtocol = "osv-sandbox-launcher-execution/v1"
const launcherExecutionFrameLimit = 4096

type launcherExecutionRequest struct {
	Protocol  string `json:"protocol"`
	Operation string `json:"operation"`
	Tenant    string `json:"tenant"`
	SessionID string `json:"session_id"`
	Nonce     string `json:"nonce"`
}

func (r launcherExecutionRequest) validate() error {
	if r.Protocol != launcherExecutionProtocol || !safeTenantID(r.Tenant) || !validSessionID(r.SessionID) ||
		!validSHA256Hex(r.Nonce) || r.Operation != "pause" && r.Operation != "resume" {
		return errors.New("invalid execution control request")
	}
	return nil
}

type launcherExecutionResponse struct {
	Protocol  string       `json:"protocol"`
	SessionID string       `json:"session_id"`
	Nonce     string       `json:"nonce"`
	Info      *SessionInfo `json:"info,omitempty"`
	Error     string       `json:"error,omitempty"`
	Code      string       `json:"code,omitempty"`
}

func (h *LauncherSessionClient) Pause(ctx context.Context) (SessionInfo, error) {
	return h.executionExchange(ctx, "pause")
}

func (h *LauncherSessionClient) Resume(ctx context.Context) (SessionInfo, error) {
	return h.executionExchange(ctx, "resume")
}

// This connection never takes h.mu: the persistent owner may be running user
// code. A response loss never permits replay or an inverse execution action.
func (h *LauncherSessionClient) executionExchange(ctx context.Context, operation string) (SessionInfo, error) {
	if h.closed.Load() {
		return SessionInfo{}, ErrSessionClosed
	}
	if !filepath.IsAbs(h.socketPath) {
		return SessionInfo{}, ErrUnavailable
	}
	identity, err := newLinuxGuestBinding(h.id)
	if err != nil {
		return SessionInfo{}, err
	}
	request := launcherExecutionRequest{Protocol: launcherExecutionProtocol, Operation: operation,
		Tenant: h.tenant, SessionID: h.id, Nonce: identity.Nonce}
	if err := request.validate(); err != nil {
		return SessionInfo{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", h.socketPath)
	if err != nil {
		return SessionInfo{}, ErrUnavailable
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return SessionInfo{}, ErrUnavailable
	}
	frame, err := readLauncherFrame(bufio.NewReaderSize(conn, launcherExecutionFrameLimit), launcherExecutionFrameLimit)
	if err != nil {
		return SessionInfo{}, ErrUnavailable
	}
	var response launcherExecutionResponse
	if decodeLauncherFrame(frame, &response) != nil || response.Protocol != launcherExecutionProtocol ||
		response.SessionID != h.id || response.Nonce != request.Nonce || (response.Info == nil) == (response.Error == "") {
		return SessionInfo{}, ErrUnavailable
	}
	if response.Error != "" {
		return SessionInfo{}, launcherSessionError(launcherSessionResponse{Error: response.Error, Code: response.Code})
	}
	wanted := "running"
	if operation == "pause" {
		wanted = "paused"
	}
	if response.Code != "" || response.Info.ID != h.id || response.Info.State != wanted || response.Info.LeaseRevision == 0 {
		return SessionInfo{}, ErrUnavailable
	}
	return *response.Info, nil
}

// The common entry point has already authenticated the Unix peer. Ownership is
// checked again here and in every VMM request; no socket path is caller supplied.
func handleLauncherExecutionConnection(parent context.Context, conn *net.UnixConn, first []byte, manager *Manager, options LauncherOptions, peer syscall.Ucred) {
	var request launcherExecutionRequest
	if len(first) > launcherExecutionFrameLimit || decodeLauncherFrame(first, &request) != nil || request.validate() != nil {
		return
	}
	response := launcherExecutionResponse{Protocol: launcherExecutionProtocol, SessionID: request.SessionID, Nonce: request.Nonce}
	write := func() {
		_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_ = json.NewEncoder(conn).Encode(response)
	}
	session, err := manager.ownedSession(request.SessionID, request.Tenant)
	if err != nil {
		response.Error, response.Code = launcherSessionErrorFields(err)
		write()
		return
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	stopDisconnect := watchSessionCreateDisconnect(conn, cancel)
	defer stopDisconnect()
	requestID, err := randomID()
	if err != nil {
		response.Error, response.Code = launcherSessionErrorFields(ErrUnavailable)
		write()
		return
	}
	audit := func(event, state, code string) error {
		if options.Audit == nil {
			return nil
		}
		if err := options.Audit.Append(AuditEvent{RequestID: requestID, Tenant: request.Tenant, PeerUID: peer.Uid,
			PeerPID: peer.Pid, JobID: request.SessionID, Event: event, State: state, Code: code}); err != nil {
			return errAuditUnavailable
		}
		return nil
	}
	if err := audit("session.execution.admitted", request.Operation, ""); err != nil {
		response.Error, response.Code = launcherSessionErrorFields(err)
		write()
		return
	}
	info, err := session.setExecutionPaused(ctx, request.Tenant, request.Operation == "pause")
	if err != nil {
		response.Error, response.Code = launcherSessionErrorFields(err)
		if response.Code == "invalid" {
			response.Error, response.Code = launcherSessionErrorFields(ErrUnavailable)
		}
		if auditErr := audit("session.execution.rejected", request.Operation, response.Code); auditErr != nil {
			_ = session.Close()
			response.Error, response.Code = launcherSessionErrorFields(auditErr)
		}
	} else if err := audit("session.execution.completed", info.State, ""); err != nil {
		_ = session.Close()
		response.Error, response.Code = launcherSessionErrorFields(err)
	} else {
		response.Info = &info
	}
	// The confirmed state remains queryable if delivery fails. The original
	// owner connection still bounds the live session; no inverse PATCH is sent.
	write()
}
