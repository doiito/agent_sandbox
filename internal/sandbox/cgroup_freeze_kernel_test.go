package sandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// This is explicitly gated hardware qualification, not a default CI fixture.
// It never adopts an existing parent cgroup or touches another process group.
func TestVMFreezerActualKernel(t *testing.T) {
	if os.Getenv("OSV_VM_FREEZER_KERNEL_TEST") != "1" {
		t.Skip("requires explicit isolated cgroup v2 kernel qualification")
	}
	parent := os.Getenv("OSV_VM_FREEZER_TEST_PARENT")
	if os.Geteuid() != 0 || !safeCgroupName(parent) || strings.Contains(parent, "/") || !strings.HasPrefix(parent, "osv-freezer-qual-") {
		t.Fatal("kernel qualification requires root and a new dedicated test parent")
	}
	parentPath := filepath.Join("/sys/fs/cgroup", parent)
	if err := os.Mkdir(parentPath, 0o700); err != nil {
		t.Fatal("refusing to adopt an existing or unavailable cgroup parent:", err)
	}
	defer func() {
		if err := os.Remove(parentPath); err != nil {
			t.Error("qualification parent was not empty:", err)
		}
	}()
	if err := os.WriteFile(filepath.Join(parentPath, "cgroup.subtree_control"), []byte("+cpu +memory +pids"), 0); err != nil {
		t.Fatal(err)
	}
	id, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	instance := "job-" + id + "-kernel"
	group := filepath.Join(parentPath, instance)
	if err := os.Mkdir(group, 0o700); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := terminateCgroupPath(group, 3*time.Second); err != nil {
			t.Error("qualification cgroup cleanup:", err)
		}
	}()
	for name, value := range map[string]string{"cpu.max": "100000 100000", "memory.max": "67108864", "pids.max": "64"} {
		if err := os.WriteFile(filepath.Join(group, name), []byte(value), 0); err != nil {
			t.Fatal(err)
		}
	}
	workdir := filepath.Join(t.TempDir(), instance)
	if err := os.Mkdir(workdir, 0o700); err != nil {
		t.Fatal(err)
	}
	counterPath := filepath.Join(workdir, "counter")
	file, err := os.OpenFile(counterPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := file.Truncate(4096); err != nil {
		t.Fatal(err)
	}
	shared, err := syscall.Mmap(int(file.Fd()), 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(shared)
	counter := (*uint64)(unsafe.Pointer(&shared[0]))
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(executable, "-test.run=^TestVMFreezerKernelChild$")
	child.Env = append(os.Environ(), "OSV_VM_FREEZER_CHILD=1", "OSV_VM_FREEZER_COUNTER="+counterPath, "GOMAXPROCS=2")
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	output := &limitedBuffer{limit: 8192}
	child.Stdout, child.Stderr = output, output
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()
	joined := false
	defer func() {
		if !joined {
			_ = child.Process.Kill()
			select {
			case <-exited:
			case <-time.After(3 * time.Second):
				t.Error("qualification child did not exit")
			}
		}
	}()
	if err := os.WriteFile(filepath.Join(group, "cgroup.procs"), []byte(fmt.Sprint(child.Process.Pid)), 0); err != nil {
		t.Fatal(err)
	}
	if err := writeProcessLease(workdir, child.Process.Pid); err != nil {
		t.Fatal(err)
	}
	lease, err := readProcessLease(filepath.Join(workdir, "lease.json"))
	if err != nil {
		t.Fatal(err)
	}
	jailer := &JailerConfig{CgroupVersion: 2, ParentCgroup: parent}
	waitProgress := func(previous uint64) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for atomic.LoadUint64(counter) <= previous {
			if time.Now().After(deadline) {
				t.Fatal("qualification child did not execute")
			}
			time.Sleep(time.Millisecond)
		}
	}
	waitProgress(0)
	stale := lease
	stale.StartTimeTicks++
	if attempted, err := setOwnedVMCgroupFrozen(context.Background(), jailer, workdir, stale, true); err == nil || attempted {
		t.Fatal("stale process generation actuated the kernel", attempted, err)
	}
	for cycle := 0; cycle < 2; cycle++ {
		if attempted, err := setOwnedVMCgroupFrozen(context.Background(), jailer, workdir, lease, true); err != nil || !attempted {
			t.Fatal("kernel freeze was not confirmed", attempted, err)
		}
		before := atomic.LoadUint64(counter)
		time.Sleep(100 * time.Millisecond)
		if after := atomic.LoadUint64(counter); after != before {
			t.Fatalf("frozen child executed: %d -> %d", before, after)
		}
		if attempted, err := setOwnedVMCgroupFrozen(context.Background(), jailer, workdir, lease, false); err != nil || !attempted {
			t.Fatal("kernel thaw was not confirmed", attempted, err)
		}
		waitProgress(before)
	}
	if err := os.WriteFile(filepath.Join(parentPath, "cgroup.freeze"), []byte("1"), 0); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(filepath.Join(group, "cgroup.events"))
		if err != nil {
			t.Fatal(err)
		}
		values, err := parseVMFreezerValues(data)
		if err != nil {
			t.Fatal(err)
		}
		if values["frozen"] == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("ancestor did not freeze the isolated child")
		}
		time.Sleep(time.Millisecond)
	}
	thaw, cancelThaw := context.WithTimeout(context.Background(), 150*time.Millisecond)
	attempted, thawErr := setOwnedVMCgroupFrozen(thaw, jailer, workdir, lease, false)
	cancelThaw()
	if !attempted || !errors.Is(thawErr, context.DeadlineExceeded) {
		t.Fatal("ancestor freeze was incorrectly acknowledged as thawed", attempted, thawErr)
	}
	if err := terminateCgroupPath(group, 3*time.Second); err != nil {
		t.Fatal("cgroup.kill did not reclaim the ancestor-frozen child", err)
	}
	select {
	case err := <-exited:
		joined = true
		var exit *exec.ExitError
		if !errors.As(err, &exit) || !exit.Sys().(syscall.WaitStatus).Signaled() || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			t.Fatal("frozen child did not terminate by SIGKILL", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("fatal signal did not terminate frozen child")
	}
	if _, _, err := readProcessStat(lease.PID); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("qualification child generation remains after Wait", err)
	}
	t.Log("actual cgroup v2: stale generation rejected before write; two freeze/thaw cycles stopped and resumed execution; ancestor-frozen thaw remained unconfirmed; cgroup.kill issued SIGKILL and the original process was reaped")
}

func TestVMFreezerKernelChild(t *testing.T) {
	if os.Getenv("OSV_VM_FREEZER_CHILD") != "1" {
		t.Skip("private subprocess helper")
	}
	file, err := os.OpenFile(os.Getenv("OSV_VM_FREEZER_COUNTER"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	shared, err := syscall.Mmap(int(file.Fd()), 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(shared)
	counter := (*uint64)(unsafe.Pointer(&shared[0]))
	for {
		atomic.AddUint64(counter, 1)
		time.Sleep(time.Millisecond)
	}
}
