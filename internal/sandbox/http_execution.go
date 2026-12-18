package sandbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

func (a *API) pauseSession(w http.ResponseWriter, r *http.Request) {
	a.changeSessionExecution(w, r, true)
}

func (a *API) resumeSession(w http.ResponseWriter, r *http.Request) {
	a.changeSessionExecution(w, r, false)
}

func (a *API) changeSessionExecution(w http.ResponseWriter, r *http.Request, paused bool) {
	s := a.lookupSession(r)
	if s == nil {
		writeJobError(w, 404, "not_found", "session not found", true)
		return
	}
	// Use the admitted owner's bound contract, even if its template has since
	// stopped admitting new VMs. Never infer support from caller-supplied data.
	if s.capability.Backend != "firecracker-linux" || !s.capability.ArtifactAuthenticated || !s.capability.Features.PauseResume {
		writeJobError(w, 501, "pause_unsupported", "live execution pause is unavailable for this session", true)
		return
	}
	var body []byte
	var err error
	if r.Body != nil {
		body, err = io.ReadAll(io.LimitReader(r.Body, 1))
	}
	if err != nil || len(body) != 0 || r.URL.RawQuery != "" || r.URL.ForceQuery {
		writeJobError(w, 400, "invalid_request", "execution action accepts no body or query options", true)
		return
	}
	if err := s.tenant.consumeRequestToken(); err != nil {
		writeSessionError(w, ErrBusy)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	var info SessionInfo
	if paused {
		info, err = s.handle.Pause(ctx)
	} else {
		info, err = s.handle.Resume(ctx)
	}
	if err != nil {
		if errors.Is(err, ErrSessionClosed) {
			s.close(a)
		}
		// The root owner reclaims an unknown PATCH outcome. A lost response
		// after confirmation leaves state queryable; never replay or invert it.
		writeSessionError(w, err)
		return
	}
	if info.Backend != s.capability.Backend || info.ArtifactManifestSHA256 != s.capability.ArtifactManifestSHA256 ||
		!info.CreatedAt.Equal(s.info.CreatedAt) || !info.MaxExpiresAt.Equal(s.info.MaxExpiresAt) {
		writeSessionError(w, ErrUnavailable)
		return
	}
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		writeSessionError(w, ErrSessionClosed)
		return
	}
	s.updateInfoLocked(info)
	s.mu.Unlock()
	writeJSON(w, 200, info)
}
