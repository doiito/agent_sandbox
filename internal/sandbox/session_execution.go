package sandbox

import (
	"context"
	"errors"
	"time"
)

var ErrSessionPaused = errors.New("session execution is paused")
var ErrSessionTransition = errors.New("session execution transition is in progress")

func liveSessionExecutionState(state string) bool { return state == "running" || state == "paused" }

// Execution pause retains the live VM and all reservations. It is independent
// of durable snapshots and is not advertised until the product gates pass.
func (s *Session) Pause(ctx context.Context, tenant string) (SessionInfo, error) {
	return s.setExecutionPaused(ctx, tenant, true)
}

func (s *Session) Resume(ctx context.Context, tenant string) (SessionInfo, error) {
	return s.setExecutionPaused(ctx, tenant, false)
}

func (s *Session) setExecutionPaused(ctx context.Context, tenant string, paused bool) (SessionInfo, error) {
	if err := ctx.Err(); err != nil {
		return SessionInfo{}, err
	}
	control, err := s.ownedVMExecutionControl(tenant)
	if err != nil {
		return SessionInfo{}, err
	}
	return s.changeExecutionState(ctx, paused, control.setPaused)
}

// control is the already bound owner's single-attempt VMM operation. Keeping
// the state commit separate also permits deterministic lifecycle race tests.
func (s *Session) changeExecutionState(ctx context.Context, paused bool, control func(context.Context, bool) (bool, error)) (SessionInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, vmmExecutionControlTimeout)
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	s.lifecycleMu.Lock()
	if err := s.executionLiveLocked(); err != nil {
		s.lifecycleMu.Unlock()
		return SessionInfo{}, err
	}
	if s.executionTransition {
		s.lifecycleMu.Unlock()
		return SessionInfo{}, ErrSessionTransition
	}
	s.executionTransition = true
	s.notifyExecutionLocked()
	s.lifecycleMu.Unlock()
	defer func() {
		s.lifecycleMu.Lock()
		s.executionTransition = false
		s.notifyExecutionLocked()
		s.lifecycleMu.Unlock()
	}()
	if err := s.waitGuestMaintenance(ctx); err != nil {
		return SessionInfo{}, err
	}
	attempted, err := control(ctx, paused)
	if err == nil {
		err = ctx.Err()
	}
	s.lifecycleMu.Lock()
	if err == nil {
		err = ctx.Err()
		if err == nil {
			err = s.executionLiveLocked()
		}
	}
	if err != nil {
		if attempted {
			// Latch before releasing the lock: no caller can observe an active
			// session or admit work with an unknown post-PATCH outcome.
			s.closed.Store(true)
			s.notifyExecutionLocked()
		}
		s.lifecycleMu.Unlock()
		if attempted {
			s.cancel()
			_ = s.Close()
			return SessionInfo{}, errors.Join(ErrUnavailable, err)
		}
		return SessionInfo{}, err
	}
	wanted := "running"
	if paused {
		wanted = "paused"
	}
	if s.info.State != wanted {
		s.info.State = wanted
		s.info.LeaseRevision++
	}
	info := s.infoSnapshotLocked()
	s.lifecycleMu.Unlock()
	return info, nil
}

// All lifecycle helpers below are host-only. They never call the guest or take
// command/port/watch locks while holding lifecycleMu.
func (s *Session) executionLiveLocked() error {
	if s.closed.Load() || s.ctx != nil && s.ctx.Err() != nil ||
		s.instance != nil && s.instance.ctx != nil && s.instance.ctx.Err() != nil ||
		!s.leaseDeadline.IsZero() && !time.Now().Before(s.leaseDeadline) ||
		!s.hardDeadline.IsZero() && !time.Now().Before(s.hardDeadline) {
		return ErrSessionClosed
	}
	return nil
}

func (s *Session) guestExecutionLocked() error {
	if err := s.executionLiveLocked(); err != nil {
		return err
	}
	if s.executionTransition {
		return ErrSessionTransition
	}
	if s.info.State == "paused" {
		return ErrSessionPaused
	}
	return nil
}

func (s *Session) admitGuestExecution() error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	return s.guestExecutionLocked()
}

func (s *Session) notifyExecutionLocked() {
	if s.executionChanged != nil {
		close(s.executionChanged)
	}
	s.executionChanged = make(chan struct{})
}

func (s *Session) executionNotificationLocked() <-chan struct{} {
	if s.executionChanged == nil {
		s.executionChanged = make(chan struct{})
	}
	return s.executionChanged
}

func (s *Session) beginGuestMaintenance() (func(), error) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if err := s.guestExecutionLocked(); err != nil {
		return nil, err
	}
	s.guestMaintenance++
	return func() {
		s.lifecycleMu.Lock()
		s.guestMaintenance--
		s.notifyExecutionLocked()
		s.lifecycleMu.Unlock()
	}, nil
}

func (s *Session) waitGuestMaintenance(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.lifecycleMu.Lock()
		err, count := s.executionLiveLocked(), s.guestMaintenance
		changed := s.executionNotificationLocked()
		s.lifecycleMu.Unlock()
		if err != nil {
			return err
		}
		if count == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.ctx.Done():
			return ErrSessionClosed
		case <-changed:
		}
	}
}

func (s *Session) waitExecutionRunning(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.lifecycleMu.Lock()
		err := s.guestExecutionLocked()
		changed := s.executionNotificationLocked()
		s.lifecycleMu.Unlock()
		if err == nil || errors.Is(err, ErrSessionClosed) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.ctx.Done():
			return ErrSessionClosed
		case <-changed:
		}
	}
}
