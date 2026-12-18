package sandbox

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This qualifies the bound VMM, Session state and independent launcher RPC on
// both production Manager/pool routes. The public HTTP/SDK capability stays off.
func TestVMExecutionControlSignedKVM(t *testing.T) {
	input := os.Getenv("OSV_NATIVE_VMM_KVM_CONFIG")
	if input == "" {
		t.Skip("requires an isolated signed native VMM control qualification fixture")
	}
	root := filepath.Dir(input)
	if os.Geteuid() != 0 || filepath.Dir(root) != "/var/lib" || filepath.Base(input) != "native-control.json" ||
		!strings.HasPrefix(filepath.Base(root), "osv-offline-validation-20261030-nativecontrol") {
		t.Fatal("invalid isolated native VMM fixture")
	}
	config, err := LoadConfig(input)
	if err != nil {
		t.Fatal(err)
	}
	if !config.Production || !config.VMExecutionControl || config.Backend != "firecracker-linux" || len(config.Templates) != 0 ||
		config.RunRoot != filepath.Join(root, "run") || config.ArtifactRoot != filepath.Join(root, "vmm-control") ||
		config.Jailer == nil || config.Jailer.ParentCgroup != filepath.Base(root) {
		t.Fatal("fixture is not a bound production Linux component target")
	}
	expectedMode := "cold"
	if config.WarmPool != nil && config.WarmPool.Enabled {
		expectedMode = "warm"
	}
	report := map[string]any{"passed": false, "component_only": false, "session_lifecycle_and_owner_rpc": true, "route": expectedMode,
		"candidate_pause_capability_enabled": true, "published_release_changed": false, "target_sessions": 0, "recovery_sessions": 0}
	defer func() {
		report["passed"] = !t.Failed()
		data, _ := json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(filepath.Join(root, "results/native-control-result.json"), append(data, '\n'), 0o600); err != nil {
			t.Error(err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	manager, err := NewManager(config)
	if err != nil {
		t.Fatal(err)
	}
	var session *Session
	var releaseTenant func()
	var audit *AuditLog
	defer func() {
		if session != nil {
			if err := session.Close(); err != nil {
				t.Error("session cleanup", err)
			}
		}
		if releaseTenant != nil {
			releaseTenant()
		}
		stopCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := manager.Shutdown(stopCtx); err != nil {
			t.Error("manager shutdown", err)
		}
		if manager.runRootLock != nil {
			if err := manager.runRootLock.Close(); err != nil {
				t.Error(err)
			}
		}
		capacity := manager.Capacity()
		if capacity.Active != 0 || capacity.Instances != 0 || capacity.Blocked {
			t.Error("owner resources remained", capacity)
		}
		report["capacity_after_shutdown"] = capacity
		if audit != nil {
			if err := audit.Close(); err != nil {
				t.Error("audit close", err)
			}
		}
	}()
	audit, err = OpenAuditLog(filepath.Join(root, "results/native-control-audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.StartWarmPool(ctx, audit); err != nil {
		t.Fatal(err)
	}
	capabilities, err := manager.Capabilities()
	if err != nil || !capabilities.Features.PauseResume {
		t.Fatal("qualified opt-in engine did not advertise live execution control", err)
	}
	auth, err := LoadAuthenticator(config.AuthPolicyPath)
	if err != nil {
		t.Fatal(err)
	}
	var tenant *tenantRuntime
	for _, candidate := range auth.tenants {
		if candidate.policy.ID == "validation-a" {
			tenant = candidate
		}
	}
	if tenant == nil || !tenant.allowsTemplate(config.Backend, manager.manifest.digestSHA256) {
		t.Fatal("fixture tenant policy is not bound to the new manifest")
	}
	rpcCtx, stopRPC := context.WithCancel(ctx)
	socket, stopListener := executionRPCListener(t, rpcCtx, manager, LauncherOptions{AllowedUID: os.Getuid(), PortAuth: auth, Audit: audit})
	defer func() { stopRPC(); stopListener() }()
	var ownerClient *LauncherSessionClient
	create := func() *Session {
		t.Helper()
		var err error
		releaseTenant, err = tenant.authorizeSessionCreate()
		if err != nil {
			t.Fatal(err)
		}
		handle, info, err := (LauncherClient{SocketPath: socket}).CreateSession(ctx, SessionCreateRequest{Backend: config.Backend,
			ArtifactManifestSHA256: manager.manifest.digestSHA256, MemoryMiB: 128, VCPUs: 1, TTLMS: 60000,
			tenantID: tenant.policy.ID}, tenant.policy.ID)
		if err != nil {
			t.Fatal(err)
		}
		ownerClient = handle
		s, err := manager.ownedSession(info.ID, tenant.policy.ID)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	session = create()
	if session.Info().StartupMode != expectedMode {
		t.Fatal("qualification did not use the requested route")
	}
	report["target_sessions"] = 1
	report["target_info"] = session.Info()
	if _, err := session.ownedVMExecutionControl("validation-b"); !errors.Is(err, ErrSessionClosed) {
		t.Fatal("another tenant obtained VMM control", err)
	}
	otherTenant := &LauncherSessionClient{id: session.info.ID, tenant: "validation-b", socketPath: socket}
	if _, err := otherTenant.Pause(ctx); !errors.Is(err, ErrSessionClosed) {
		t.Fatal("another tenant obtained execution RPC", err)
	}
	control, err := session.ownedVMExecutionControl(tenant.policy.ID)
	if err != nil {
		t.Fatal(err)
	}
	lease, err := readVMFreezerLease(filepath.Join(session.workdir, "lease.json"))
	if err != nil {
		t.Fatal(err)
	}
	report["target_vm_id"] = session.instance.id
	report["target_lease"] = lease
	marker := base64.StdEncoding.EncodeToString([]byte("preserved-workspace"))
	if _, err := session.File(ctx, SessionFileRequest{Action: "write", Path: "/workspace/native-control-marker", DataBase64: &marker}); err != nil {
		t.Fatal(err)
	}
	command, err := session.StartCommand(SessionCommandRequest{Entrypoint: "/bin/bash", Args: []string{"-c",
		"volatile=kept-in-guest-memory; printf 'ready\\n'; while ! read -r -t 0.01 trigger; do :; done; printf '%s:%s' \"$volatile\" \"$trigger\""},
		TimeoutMS: 20000, InteractiveStdin: true})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		page, err := session.PollCommand(command.ID, 0)
		if err != nil || page.Complete {
			t.Fatal("volatile command failed before pause", err, page.Info)
		}
		if page.Info.PID > 1 && len(page.Events) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("volatile command did not become ready")
		}
		time.Sleep(time.Millisecond)
	}
	pause := func() {
		t.Helper()
		before, err := readVMFreezerVCPUs(lease.PID, 1)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
		active, err := readVMFreezerVCPUs(lease.PID, 1)
		if err != nil {
			t.Fatal(err)
		}
		progress := false
		for tid, first := range before {
			if value := active[tid]; value.StartTicks != first.StartTicks {
				t.Fatal("VCPU generation changed before pause")
			} else if value.RuntimeNS > first.RuntimeNS {
				progress = true
			}
		}
		if !progress {
			t.Fatal("guest execution was not observed before pause")
		}
		prior := session.Info()
		info, err := ownerClient.Pause(ctx)
		if err != nil || info.State != "paused" || info.LeaseRevision != prior.LeaseRevision+1 || !info.ExpiresAt.Equal(prior.ExpiresAt) {
			t.Fatal("owner RPC pause", info, err)
		}
		// The acknowledged VCPU may still finish its host pause handler. This
		// is a bounded functional observation, not a startup latency sample.
		time.Sleep(10 * time.Millisecond)
		paused, err := readVMFreezerVCPUs(lease.PID, 1)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		still, err := readVMFreezerVCPUs(lease.PID, 1)
		if err != nil {
			t.Fatal(err)
		}
		for tid, first := range paused {
			if still[tid] != first {
				t.Fatal("VCPU continued executing while paused")
			}
		}
		if repeated, err := ownerClient.Pause(ctx); err != nil || repeated.LeaseRevision != info.LeaseRevision || repeated.State != "paused" {
			t.Fatal("idempotent owner pause changed metadata", repeated, err)
		}
		if state, err := control.state(ctx); err != nil || state != "Paused" || manager.Capacity().Active != 1 {
			t.Fatal("pause confirmation or active reservation changed", state, err)
		}
		if extra, err := tenant.acquireConcurrent(); err == nil {
			extra()
			t.Fatal("paused tenant reservation was released")
		}
		current, err := readVMFreezerLease(filepath.Join(session.workdir, "lease.json"))
		if err != nil || !sameFreezerLease(lease, current) {
			t.Fatal("pause changed VM ownership", err)
		}
	}
	pause()
	if err := ownerClient.Ping(ctx); err != nil || session.Info().State != "paused" {
		t.Fatal("paused heartbeat rejected the live owner", err)
	}
	if info, err := ownerClient.Info(ctx); err != nil || info.State != "paused" {
		t.Fatal("paused independent metadata", info, err)
	}
	if info, err := ownerClient.SetTimeout(ctx, 30000); err != nil || info.State != "paused" {
		t.Fatal("paused owner renewal", info, err)
	}
	if _, err := session.File(ctx, SessionFileRequest{Action: "read", Path: "/workspace/native-control-marker"}); !errors.Is(err, ErrSessionPaused) {
		t.Fatal("paused guest file admission", err)
	}
	if _, err := ownerClient.SubmitCommandInput(ctx, command.ID, SessionCommandInputRequest{DataBase64: base64.StdEncoding.EncodeToString([]byte("must-not-send\n"))}); !errors.Is(err, ErrSessionPaused) {
		t.Fatal("paused owner stdin admission", err)
	}
	if _, err := ownerClient.CancelCommand(ctx, command.ID); !errors.Is(err, ErrSessionPaused) {
		t.Fatal("paused owner command cancellation", err)
	}
	if page, err := ownerClient.PollCommand(ctx, command.ID, 0); err != nil || page.Complete {
		t.Fatal("paused owner command journal unavailable", err)
	}
	resumed, err := ownerClient.Resume(ctx)
	if err != nil || resumed.State != "running" {
		t.Fatal("owner RPC resume", resumed, err)
	}
	if repeated, err := ownerClient.Resume(ctx); err != nil || repeated.State != "running" || repeated.LeaseRevision != resumed.LeaseRevision {
		t.Fatal("idempotent owner resume", repeated, err)
	}
	report["paused_info_heartbeat_renewal_and_guest_admission"] = true
	inputReceipt, err := session.SubmitCommandInput(command.ID, SessionCommandInputRequest{DataBase64: base64.StdEncoding.EncodeToString([]byte("go\n"))})
	if err != nil {
		t.Fatal("original command input after resume", err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for {
		page, err := session.PollCommand(command.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		if page.Complete {
			if page.Result == nil || page.Info.State != "succeeded" {
				t.Fatal("volatile command did not continue", page.Info)
			}
			var result struct {
				Stdout string `json:"stdout"`
			}
			if json.Unmarshal(page.Result.RunResult.GuestResult, &result) != nil || result.Stdout != "ready\nkept-in-guest-memory:go" {
				t.Fatal("guest memory or original command continuation was lost")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("original command did not complete after resume")
		}
		time.Sleep(time.Millisecond)
	}
	inputReceipt, err = session.PollCommandInput(command.ID, inputReceipt.Sequence)
	if err != nil || inputReceipt.WrittenBytes != 3 || inputReceipt.State != "delivered" {
		t.Fatal("original command did not acknowledge post-resume input", inputReceipt.State, err)
	}
	file, err := session.File(ctx, SessionFileRequest{Action: "read", Path: "/workspace/native-control-marker"})
	if err != nil || file.DataBase64 == nil || *file.DataBase64 != marker {
		t.Fatal("fresh guest file request after resume failed", err)
	}
	report["original_command_and_volatile_memory_resumed"] = true
	report["fresh_vsock_workspace_after_resume"] = true
	command, err = session.StartCommand(SessionCommandRequest{Entrypoint: "/bin/sh", Args: []string{"-c", "while :; do :; done"}, TimeoutMS: 20000})
	if err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for {
		page, err := session.PollCommand(command.ID, 0)
		if err != nil || page.Complete {
			t.Fatal("kill fixture command failed", err)
		}
		if page.Info.PID > 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("kill fixture did not start")
		}
		time.Sleep(time.Millisecond)
	}
	pause()
	if err := ownerClient.Close(); err != nil {
		t.Fatal("paused owner close", err)
	}
	if _, _, err := readProcessStat(lease.PID); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("original paused VM was not reaped", err)
	}
	if attempted, err := control.setPaused(ctx, false); attempted || !errors.Is(err, ErrSessionClosed) {
		t.Fatal("closed owner accepted another control action", attempted, err)
	}
	session = nil
	releaseTenant()
	releaseTenant = nil
	report["paused_owner_close_reaped_original_process"] = true
	session = create()
	report["recovery_sessions"] = 1
	report["recovery_info"] = session.Info()
	if _, err := session.File(ctx, SessionFileRequest{Action: "read", Path: "/workspace/native-control-marker"}); !errors.Is(err, ErrFileNotFound) {
		t.Fatal("previous tenant workspace survived into a fresh session", err)
	}
	// This second owner is idle. Close must skip the guest shutdown wait even
	// when no command holds opMu.
	if info, err := ownerClient.Pause(ctx); err != nil || info.State != "paused" {
		t.Fatal("idle recovery owner pause", info, err)
	}
	started := time.Now()
	if err := ownerClient.Close(); err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > time.Second {
		t.Fatal("idle paused Close waited for guest shutdown")
	}
	session = nil
	releaseTenant()
	releaseTenant = nil
	report["idle_paused_owner_close_without_guest_wait"] = true
	// Expiry is enforced by the original host lease while the VMM is paused.
	session = create()
	if info, err := ownerClient.SetTimeout(ctx, 1000); err != nil || info.State != "running" {
		t.Fatal("TTL fixture renewal", info, err)
	}
	if info, err := ownerClient.Pause(ctx); err != nil || info.State != "paused" {
		t.Fatal("TTL fixture pause", info, err)
	}
	expiredPID := session.instance.command.Process.Pid
	waitWarm(t, func() bool { return session.Info().State == "closed" && manager.Capacity().Active == 0 })
	if _, _, err := readProcessStat(expiredPID); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("paused TTL owner process remained", err)
	}
	if _, err := ownerClient.Resume(ctx); !errors.Is(err, ErrSessionClosed) {
		t.Fatal("expired paused owner resumed", err)
	}
	_ = ownerClient.Close()
	session = nil
	releaseTenant()
	releaseTenant = nil
	report["paused_ttl_reaped_and_cannot_resurrect"] = true
	// Losing the actual persistent launcher owner connection, without Close,
	// must reap the idle paused VM while independent control sockets stay open.
	session = create()
	if _, err := ownerClient.Pause(ctx); err != nil {
		t.Fatal(err)
	}
	lostPID := session.instance.command.Process.Pid
	if err := ownerClient.conn.Close(); err != nil {
		t.Fatal(err)
	}
	waitWarm(t, func() bool { return session.Info().State == "closed" && manager.Capacity().Active == 0 })
	if _, _, err := readProcessStat(lostPID); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("disconnected paused owner process remained", err)
	}
	session = nil
	releaseTenant()
	releaseTenant = nil
	report["paused_actual_owner_disconnect_reaped"] = true
	report["additional_lifecycle_sessions"] = 2
	report["tenant_and_physical_capacity_recovered"] = true
	report["original_generation_and_lease_retained"] = true
	t.Log("signed VMM Session/owner RPC: pause/resume, memory, vsock, quotas, heartbeat/renewal, busy/idle close, TTL and actual owner disconnect passed")
}
