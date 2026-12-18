package sandbox

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVMExecutionControlEngineRequiresArchitectureBoundPair(t *testing.T) {
	amd := SignedArtifactManifest{FirecrackerSHA256: "8227875ceda44177a4d501052dae4a2f9d7837362f5399f02cf0748e68418377", JailerSHA256: "99832d2270741af67ffacd46da716b4b016338541af5a742907ab965b2e9ac9e"}
	arm := SignedArtifactManifest{FirecrackerSHA256: "f7168507c37b2b047ea2b30433cbe4faa3986c36d1209c046fd1814118ce3d48", JailerSHA256: "2e5288aebe6537cd77480c2dfa98f453e1d6d68b847aece44a29cce33ed00843"}
	config := Config{Backend: "firecracker-linux", VMExecutionControl: true}
	if err := validateVMExecutionControlEngine(config, nil, "amd64"); err == nil {
		t.Fatal("unsigned control target accepted")
	}
	for _, row := range []struct {
		manifest SignedArtifactManifest
		arch     string
		accepted bool
	}{{amd, "amd64", true}, {arm, "arm64", true}, {amd, "arm64", false}, {arm, "amd64", false},
		{amd, "unknown", false}, {SignedArtifactManifest{FirecrackerSHA256: amd.FirecrackerSHA256, JailerSHA256: arm.JailerSHA256}, "amd64", false},
		{SignedArtifactManifest{FirecrackerSHA256: strings.Repeat("0", 64), JailerSHA256: amd.JailerSHA256}, "amd64", false}} {
		if err := validateVMExecutionControlEngine(config, &row.manifest, row.arch); (err == nil) != row.accepted {
			t.Fatal("engine pair policy changed", row.arch, row.accepted, err)
		}
	}
	config.VMExecutionControl = false
	if err := validateVMExecutionControlEngine(config, nil, "amd64"); err != nil {
		t.Fatal("default-off configuration was changed", err)
	}
	config.VMExecutionControl, config.Backend = true, "firecracker-osv"
	if err := validateVMExecutionControlEngine(config, nil, "amd64"); err != nil {
		t.Fatal("Linux control opt-in changed OSv", err)
	}
}

func TestVMExecutionControlBackendManagementSocketOptIn(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"kernel", "rootfs.ext4"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o444); err != nil {
			t.Fatal(err)
		}
	}
	backend := FirecrackerLinuxBackend{Path: "/engine/firecracker",
		Jailer: &JailerConfig{Path: "/engine/jailer", UID: os.Getuid(), GID: os.Getgid(), CgroupVersion: 2, MemoryOverheadMiB: 64},
		Guest:  LinuxGuestConfig{ScratchMiB: 32, InputMiB: 16, VsockPort: 5000, MkfsPath: "/bin/true"}}
	for _, enabled := range []bool{false, true} {
		workdir, err := os.MkdirTemp(root, "job-0123456789abcdef01234567-")
		if err != nil {
			t.Fatal(err)
		}
		backend.ExecutionControl = enabled
		command, err := backend.Command(context.Background(), RunRequest{Entrypoint: "/bin/sh", MemoryMiB: 128, VCPUs: 1},
			ResolvedArtifacts{KernelPath: filepath.Join(root, "kernel"), ImagePath: filepath.Join(root, "rootfs.ext4"), Format: "raw"}, workdir)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Join(command.Args, " ")
		if strings.Contains(args, "--api-sock /vmm.api") != enabled || strings.Contains(args, "--no-api") == enabled {
			t.Fatal("management mode was changed without opt-in", enabled, args)
		}
		if !strings.Contains(args, "--config-file /config.json") || !strings.Contains(args, "--cgroup-version 2") {
			t.Fatal("management opt-in changed guest/config isolation", args)
		}
		if _, err := os.Lstat(filepath.Join(workdir, "vmm.api")); !os.IsNotExist(err) {
			t.Fatal("backend created a host-side replacement for the jailed socket", err)
		}
	}
}

func TestVMExecutionControlPreparedBackendRetainsManagementMode(t *testing.T) {
	m := &Manager{config: Config{Backend: "firecracker-linux"},
		manifest: &SignedArtifactManifest{digestSHA256: strings.Repeat("a", 64)},
		backend:  FirecrackerLinuxBackend{ExecutionControl: true}}
	prepared, err := newPristineVMBackend(m)
	if err != nil {
		t.Fatal(err)
	}
	linux, ok := prepared.(linuxPristineVMBackend)
	if !ok || !linux.Pristine || !linux.ExecutionControl {
		t.Fatal("pool startup lost management control opt-in")
	}
}

func TestVMExecutionControlColdAndWarmHaveDistinctVMAndSessionIDs(t *testing.T) {
	vmID, sessionID, tenant := "0123456789abcdef01234567", "fedcba9876543210fedcba98", "tenant-a"
	instance := "job-" + vmID + "-1"
	lease := processLease{Protocol: "osv-sandbox-lease/v1", InstanceID: instance}
	if !matchesVMExecutionControlBinding(vmID, "", sessionID, tenant, instance, lease) {
		t.Fatal("cold process-only lease was incorrectly required to use the session ID")
	}
	if matchesVMExecutionControlBinding(sessionID, "", sessionID, tenant, instance, lease) {
		t.Fatal("another VM instance was accepted through the session ID")
	}
	lease.VMID, lease.PoolKey, lease.Phase, lease.RequestID, lease.Tenant = vmID, "profile", string(vmActive), sessionID, tenant
	if !matchesVMExecutionControlBinding(vmID, "profile", sessionID, tenant, instance, lease) {
		t.Fatal("warm active claim did not preserve the separate identities")
	}
	for _, change := range []func(*processLease){
		func(v *processLease) { v.RequestID = vmID },
		func(v *processLease) { v.Tenant = "tenant-b" },
		func(v *processLease) { v.Phase = string(vmReady) },
		func(v *processLease) { v.VMID = sessionID },
		func(v *processLease) { v.PoolKey = "other-profile" },
	} {
		altered := lease
		change(&altered)
		if matchesVMExecutionControlBinding(vmID, "profile", sessionID, tenant, instance, altered) {
			t.Fatal("another warm claim was accepted")
		}
	}
}
