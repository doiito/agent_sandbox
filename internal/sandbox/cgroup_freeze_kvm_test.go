package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type vmFreezerKVMFixture struct {
	ParentCgroup    string       `json:"parent_cgroup"`
	Workdir         string       `json:"workdir"`
	Lease           processLease `json:"lease"`
	FirecrackerSHA  string       `json:"firecracker_sha256"`
	VCPUs           int          `json:"vcpus"`
	KillWhileFrozen bool         `json:"kill_while_frozen"`
}

type vmFreezerCPUObservation struct {
	StartTicks uint64
	RuntimeNS  uint64
}

func readVMFreezerVCPUs(pid, count int) (map[int]vmFreezerCPUObservation, error) {
	root := filepath.Join("/proc", strconv.Itoa(pid), "task")
	tasks, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	values := make(map[int]vmFreezerCPUObservation)
	for _, task := range tasks {
		path := filepath.Join(root, task.Name())
		comm, err := os.ReadFile(filepath.Join(path, "comm"))
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(strings.TrimSpace(string(comm)), "fc_vcpu") {
			continue
		}
		tid, err := strconv.Atoi(task.Name())
		if err != nil {
			return nil, err
		}
		ticks, _, err := readProcessStat(tid)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(filepath.Join(path, "schedstat"))
		if err != nil {
			return nil, err
		}
		fields := strings.Fields(string(data))
		if len(fields) != 3 {
			return nil, errors.New("invalid VCPU scheduler observation")
		}
		runtime, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil || runtime == 0 {
			return nil, errors.New("VCPU has not executed")
		}
		values[tid] = vmFreezerCPUObservation{StartTicks: ticks, RuntimeNS: runtime}
	}
	if len(values) != count || count < 1 {
		return nil, errors.New("unexpected actual VCPU thread set")
	}
	return values, nil
}

func TestVMFreezerProvisionedKVM(t *testing.T) {
	input := os.Getenv("OSV_VM_FREEZER_KVM_FIXTURE")
	if input == "" {
		t.Skip("requires a privately provisioned, signed KVM session fixture")
	}
	if os.Geteuid() != 0 {
		t.Fatal("KVM freezer qualification requires its root controller")
	}
	file, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var fixture vmFreezerKVMFixture
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	if !safeCgroupName(fixture.ParentCgroup) || strings.Contains(fixture.ParentCgroup, "/") ||
		!strings.HasPrefix(fixture.ParentCgroup, "osv-offline-validation-20261030-freezerqual") ||
		filepath.Dir(fixture.Workdir) != filepath.Join("/var/lib", fixture.ParentCgroup, "run") ||
		!validSHA256Hex(fixture.FirecrackerSHA) {
		t.Fatal("fixture is not an isolated, bound KVM qualification target")
	}
	pid := fixture.Lease.PID
	executable := filepath.Join("/proc", strconv.Itoa(pid), "exe")
	if digest, err := fileSHA256(executable); err != nil || digest != fixture.FirecrackerSHA {
		t.Fatal("actual process does not match the pinned Firecracker executable", err)
	}
	jailer := &JailerConfig{CgroupVersion: 2, ParentCgroup: fixture.ParentCgroup}
	before, err := readVMFreezerVCPUs(pid, fixture.VCPUs)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	active, err := readVMFreezerVCPUs(pid, fixture.VCPUs)
	if err != nil {
		t.Fatal(err)
	}
	progress := false
	for tid, first := range before {
		if after := active[tid]; after.StartTicks != first.StartTicks {
			t.Fatal("VCPU generation changed before freezing")
		} else if after.RuntimeNS > first.RuntimeNS {
			progress = true
		}
	}
	if !progress {
		t.Fatal("fixture did not demonstrate active guest execution before pause")
	}
	if attempted, err := setOwnedVMCgroupFrozen(context.Background(), jailer, fixture.Workdir, fixture.Lease, true); err != nil || !attempted {
		t.Fatal("actual KVM freeze failed", attempted, err)
	}
	paused, err := readVMFreezerVCPUs(pid, fixture.VCPUs)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	still, err := readVMFreezerVCPUs(pid, fixture.VCPUs)
	if err != nil {
		t.Fatal(err)
	}
	for tid, observation := range paused {
		if still[tid] != observation {
			t.Fatal("actual VCPU continued running or changed generation while frozen")
		}
	}
	if fixture.KillWhileFrozen {
		if err := cleanupCgroupWithDeadline(fixture.ParentCgroup, filepath.Base(fixture.Workdir), 3*time.Second); err != nil {
			t.Fatal("frozen KVM was not reclaimed", err)
		}
		deadline := time.Now().Add(3 * time.Second)
		for {
			_, _, err := readProcessStat(pid)
			if errors.Is(err, os.ErrNotExist) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("original KVM process remained after frozen cgroup kill")
			}
			time.Sleep(time.Millisecond)
		}
		t.Log("actual pinned KVM: active VCPU stopped; frozen cgroup kill reclaimed the same process generation")
		return
	}
	if attempted, err := setOwnedVMCgroupFrozen(context.Background(), jailer, fixture.Workdir, fixture.Lease, false); err != nil || !attempted {
		t.Fatal("actual KVM thaw failed", attempted, err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		resumed, err := readVMFreezerVCPUs(pid, fixture.VCPUs)
		if err != nil {
			t.Fatal(err)
		}
		for tid, first := range paused {
			if after := resumed[tid]; after.StartTicks != first.StartTicks {
				t.Fatal("resume adopted another VCPU generation")
			} else if after.RuntimeNS > first.RuntimeNS {
				t.Log("actual pinned KVM: active VCPU stopped and resumed with the same process and thread generations")
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("original VCPU did not execute after thaw")
		}
		time.Sleep(time.Millisecond)
	}
}
