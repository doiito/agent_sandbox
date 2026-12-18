package sandbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Version strings are observations, not authority. Opt-in requires a signed
// manifest already verified against these qualified candidate executable bytes.
// Broader host/guest and product qualification is still required before the
// public pause_resume capability can be advertised.
func validateVMExecutionControlEngine(config Config, manifest *SignedArtifactManifest, arch string) error {
	if !config.VMExecutionControl || config.Backend != "firecracker-linux" {
		return nil
	}
	if manifest == nil {
		return errors.New("VM execution control requires signed engine binding")
	}
	var firecracker, jailer string
	switch arch {
	case "amd64":
		firecracker = "8227875ceda44177a4d501052dae4a2f9d7837362f5399f02cf0748e68418377"
		jailer = "99832d2270741af67ffacd46da716b4b016338541af5a742907ab965b2e9ac9e"
	case "arm64":
		firecracker = "f7168507c37b2b047ea2b30433cbe4faa3986c36d1209c046fd1814118ce3d48"
		jailer = "2e5288aebe6537cd77480c2dfa98f453e1d6d68b847aece44a29cce33ed00843"
	default:
		return errors.New("VM execution control architecture is unqualified")
	}
	if manifest.FirecrackerSHA256 != firecracker || manifest.JailerSHA256 != jailer {
		return errors.New("VM execution control requires the bound Firecracker 1.16.2 engine pair")
	}
	return nil
}

func (s *Session) ownedVMExecutionControl(tenant string) (firecrackerVMControl, error) {
	if s == nil || s.manager == nil || !s.backend.ExecutionControl || s.instance == nil ||
		s.instance.command == nil || s.instance.command.Process == nil || s.instance.physical == nil ||
		s.manager.config.Jailer == nil || !safeTenantID(tenant) || !filepath.IsAbs(s.workdir) ||
		filepath.Clean(s.workdir) != s.workdir || filepath.Dir(s.workdir) != s.manager.config.RunRoot {
		return firecrackerVMControl{}, ErrUnavailable
	}
	v := s.instance
	if s.ctx == nil || v.ctx == nil {
		return firecrackerVMControl{}, ErrUnavailable
	}
	if owned, err := s.manager.ownedSession(s.info.ID, tenant); err != nil || owned != s {
		return firecrackerVMControl{}, ErrSessionClosed
	}
	instance := filepath.Base(s.workdir)
	uid := v.physical.identity.uid
	if !validJobInstanceID(instance) || uid <= 0 || uint64(uid) > 1<<32-1 || v.workdir != s.workdir {
		return firecrackerVMControl{}, ErrUnavailable
	}
	lease, err := readVMFreezerLease(filepath.Join(s.workdir, "lease.json"))
	if err != nil || lease.PID <= 1 || lease.PID == os.Getpid() || lease.PID != v.command.Process.Pid ||
		lease.InstanceID != instance || lease.StartTimeTicks == 0 || lease.CreatedAt.IsZero() {
		return firecrackerVMControl{}, ErrUnavailable
	}
	// Cold v2 sessions have a distinct VM ID and a process-only lease. Their
	// session binding is the registered Session's immutable instance pointer.
	if !matchesVMExecutionControlBinding(v.id, v.poolKey, s.info.ID, tenant, instance, lease) {
		return firecrackerVMControl{}, ErrUnavailable
	}
	verify := func() error {
		if s.closed.Load() || s.ctx.Err() != nil || v.ctx.Err() != nil || s.Info().State == "closed" {
			return ErrSessionClosed
		}
		owned, err := s.manager.ownedSession(s.info.ID, tenant)
		if err != nil || owned != s {
			return ErrSessionClosed
		}
		v.mu.Lock()
		active := v.state == vmActive
		v.mu.Unlock()
		if !active {
			return ErrSessionClosed
		}
		current, err := readVMFreezerLease(filepath.Join(s.workdir, "lease.json"))
		if err != nil || !sameFreezerLease(lease, current) {
			return errors.New("VM control lease generation changed")
		}
		ticks, state, err := readProcessStat(lease.PID)
		if err != nil || ticks != lease.StartTimeTicks || !strings.ContainsRune("RSDTtKWPI", rune(state)) {
			return errors.New("VM control process generation is not live")
		}
		return verifyPristineCgroup(s.manager.config.Jailer, lease.PID, s.workdir)
	}
	if err := verify(); err != nil {
		return firecrackerVMControl{}, err
	}
	socket, err := jailedFirecrackerVsockPath(s.backend.Path, s.workdir)
	if err != nil {
		return firecrackerVMControl{}, err
	}
	return newFirecrackerVMControl(filepath.Join(filepath.Dir(socket), "vmm.api"), instance, "1.16.2", lease.PID, uint32(uid), verify)
}

func matchesVMExecutionControlBinding(vmID, poolKey, sessionID, tenant, instance string, lease processLease) bool {
	if !canonicalJobID(vmID) || !canonicalJobID(sessionID) || !safeTenantID(tenant) ||
		!validJobInstanceID(instance) || !strings.HasPrefix(instance, "job-"+vmID+"-") ||
		lease.Protocol != "osv-sandbox-lease/v1" || lease.InstanceID != instance {
		return false
	}
	if poolKey == "" {
		return lease.PoolKey == "" && lease.VMID == "" && lease.Phase == "" && lease.RequestID == "" && lease.Tenant == ""
	}
	return lease.PoolKey == poolKey && lease.VMID == vmID && lease.Phase == string(vmActive) &&
		lease.RequestID == sessionID && lease.Tenant == tenant
}
