package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type vmFreezerHarness struct {
	requested string
	writes    []bool
	verifies  int
	events    func() []byte
	verify    func(int) error
	write     func()
}

func (h *vmFreezerHarness) control() vmFreezerControl {
	return vmFreezerControl{
		verify: func() error {
			h.verifies++
			if h.verify != nil {
				return h.verify(h.verifies)
			}
			return nil
		},
		write: func(frozen bool) error {
			h.writes = append(h.writes, frozen)
			h.requested = "0\n"
			if frozen {
				h.requested = "1\n"
			}
			if h.write != nil {
				h.write()
			}
			return nil
		},
		read: func(name string, _ int) ([]byte, error) {
			if name == "cgroup.freeze" {
				return []byte(h.requested), nil
			}
			if name == "cgroup.events" {
				if h.events != nil {
					return h.events(), nil
				}
				return []byte("populated 1\nfrozen " + strings.TrimSpace(h.requested) + "\n"), nil
			}
			return nil, errors.New("unexpected control read")
		},
	}
}

func TestVMFreezerWaitsForKernelCompletion(t *testing.T) {
	h := vmFreezerHarness{}
	reads := 0
	h.events = func() []byte {
		reads++
		if reads < 3 {
			return []byte("populated 1\nfrozen 0\n")
		}
		return []byte("populated 1\nfrozen 1\n")
	}
	attempted, err := h.control().apply(context.Background(), true)
	if err != nil || !attempted || reads != 3 || len(h.writes) != 1 || !h.writes[0] || h.verifies != 2 {
		t.Fatalf("asynchronous freeze was not confirmed with the same owner: %v %v reads=%d writes=%v checks=%d", attempted, err, reads, h.writes, h.verifies)
	}
}

func TestVMFreezerThawNeedsEffectiveUnfrozenState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := vmFreezerHarness{events: func() []byte {
		cancel()
		return []byte("populated 1\nfrozen 1\n") // An ancestor still freezes the VM.
	}}
	attempted, err := h.control().apply(ctx, false)
	if !attempted || !errors.Is(err, context.Canceled) || len(h.writes) != 1 || h.writes[0] {
		t.Fatalf("ancestor freeze was accepted as resumed or retried: %v %v %v", attempted, err, h.writes)
	}
}

func TestVMFreezerCancellationBeforeWriteDoesNotActuate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h := vmFreezerHarness{}
	attempted, err := h.control().apply(ctx, true)
	if attempted || !errors.Is(err, context.Canceled) || len(h.writes) != 0 || h.verifies != 0 {
		t.Fatalf("cancelled request touched the VM: %v %v %v", attempted, err, h.writes)
	}
}

func TestVMFreezerCancellationAfterWriteKeepsOutcomeUnknown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := vmFreezerHarness{write: cancel}
	attempted, err := h.control().apply(ctx, true)
	if !attempted || !errors.Is(err, context.Canceled) || len(h.writes) != 1 || !h.writes[0] {
		t.Fatalf("uncertain write was acknowledged or blindly reversed: %v %v %v", attempted, err, h.writes)
	}
}

func TestVMFreezerRejectsOwnerChangesOnEitherSideOfWrite(t *testing.T) {
	stale := errors.New("owner generation changed")
	for _, failAt := range []int{1, 2} {
		h := vmFreezerHarness{verify: func(n int) error {
			if n == failAt {
				return stale
			}
			return nil
		}}
		attempted, err := h.control().apply(context.Background(), true)
		if !errors.Is(err, stale) || attempted != (failAt == 2) || len(h.writes) != failAt-1 {
			t.Fatalf("generation guard %d: attempted=%v error=%v writes=%v", failAt, attempted, err, h.writes)
		}
	}
}

func TestVMFreezerRejectsExternalRequestChanges(t *testing.T) {
	h := vmFreezerHarness{}
	h.write = func() { h.requested = "0\n" }
	attempted, err := h.control().apply(context.Background(), true)
	if !attempted || err == nil || len(h.writes) != 1 {
		t.Fatalf("overwritten freeze request accepted: %v %v", attempted, err)
	}
}

func TestVMFreezerRejectsIncompleteEmptyAndMalformedEvents(t *testing.T) {
	cases := map[string]string{
		"empty":          "",
		"unterminated":   "populated 1\nfrozen 1",
		"missing-state":  "populated 1\n",
		"missing-member": "frozen 1\n",
		"empty-target":   "populated 0\nfrozen 1\n",
		"non-boolean":    "populated 1\nfrozen 2\n",
		"bad-populated":  "populated 2\nfrozen 1\n",
		"duplicate":      "populated 1\nfrozen 0\nfrozen 1\n",
		"negative":       "populated 1\nfrozen -1\n",
		"non-decimal":    "populated 1\nfrozen 0x1\n",
		"non-canonical":  "populated 1\nfrozen 01\n",
		"extra-fields":   "populated 1 extra\nfrozen 1\n",
		"overflow":       "populated 1\nfrozen 18446744073709551616\n",
		"over-limit":     strings.Repeat("x", vmFreezerReadLimit) + "\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			h := vmFreezerHarness{events: func() []byte { return []byte(body) }}
			attempted, err := h.control().apply(context.Background(), true)
			if !attempted || err == nil || len(h.writes) != 1 {
				t.Fatalf("invalid events acknowledged or retried: %v %v %v", attempted, err, h.writes)
			}
		})
	}
}

func TestVMFreezerConfirmationAcceptsAdditionalKernelCounters(t *testing.T) {
	h := vmFreezerHarness{events: func() []byte { return []byte("populated 1\nfrozen 0\nfuture_counter 42\n") }}
	attempted, err := h.control().apply(context.Background(), false)
	if !attempted || err != nil {
		t.Fatal(attempted, err)
	}
}

func TestVMFreezerIOFailureDoesNotGuessOrRetry(t *testing.T) {
	for _, writeFails := range []bool{false, true} {
		h := vmFreezerHarness{}
		control := h.control()
		fault := errors.New("kernel control unavailable")
		if writeFails {
			control.write = func(bool) error { h.writes = append(h.writes, true); return fault }
		} else {
			control.read = func(string, int) ([]byte, error) { return nil, fault }
		}
		attempted, err := control.apply(context.Background(), true)
		if !attempted || !errors.Is(err, fault) || len(h.writes) != 1 {
			t.Fatalf("I/O failure did not preserve uncertainty: %v %v %v", attempted, err, h.writes)
		}
	}
}

func TestVMFreezerLeaseBindsGenerationTenantAndClaim(t *testing.T) {
	a := processLease{Protocol: "osv-sandbox-lease/v1", InstanceID: "job-0123456789abcdef01234567-1", PID: 42,
		StartTimeTicks: 100, VMID: "vm", PoolKey: "profile", Phase: "active", RequestID: "request", Tenant: "tenant-a", CreatedAt: time.Now().UTC()}
	b := a
	b.CreatedAt = a.CreatedAt.In(time.FixedZone("other", 3600))
	if !sameFreezerLease(a, b) {
		t.Fatal("serialization-equivalent timestamp lost its identity")
	}
	for _, change := range []func(*processLease){
		func(v *processLease) { v.StartTimeTicks++ },
		func(v *processLease) { v.Tenant = "tenant-b" },
		func(v *processLease) { v.RequestID = "other-request" },
		func(v *processLease) { v.Phase = "ready" },
		func(v *processLease) { v.PoolKey = "other-profile" },
	} {
		b = a
		change(&b)
		if sameFreezerLease(a, b) {
			t.Fatal("a different VM claim was accepted")
		}
	}
}

func TestVMFreezerControlsDoNotCreateFilesOrFollowLinks(t *testing.T) {
	directory := t.TempDir()
	parent, err := os.Open(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	if err := writeVMFreezeAt(int(parent.Fd()), true); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing kernel control was created", err)
	}
	outside := filepath.Join(t.TempDir(), "unrelated")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(directory, "cgroup.freeze")); err != nil {
		t.Fatal(err)
	}
	if err := writeVMFreezeAt(int(parent.Fd()), true); err == nil {
		t.Fatal("followed a writable control link")
	}
	if _, err := readVMFreezerFileAt(int(parent.Fd()), "cgroup.freeze", 64); err == nil {
		t.Fatal("followed a readable control link")
	}
	data, err := os.ReadFile(outside)
	if err != nil || string(data) != "untouched" {
		t.Fatal("unrelated file changed", err)
	}
	if _, err := readVMFreezerFileAt(int(parent.Fd()), "../unrelated", 64); err == nil {
		t.Fatal("accepted a path rather than a fixed kernel control name")
	}
}

func TestVMFreezerReadsAreBoundedAndWritesExact(t *testing.T) {
	directory := t.TempDir()
	file := filepath.Join(directory, "cgroup.freeze")
	if err := os.WriteFile(file, []byte("0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	parent, err := os.Open(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	for _, desired := range []bool{true, false} {
		if err := writeVMFreezeAt(int(parent.Fd()), desired); err != nil {
			t.Fatal(err)
		}
		data, err := readVMFreezerFileAt(int(parent.Fd()), "cgroup.freeze", 2)
		want := "0\n"
		if desired {
			want = "1\n"
		}
		if err != nil || string(data) != want {
			t.Fatal("incorrect kernel control value", err)
		}
	}
	if _, err := readVMFreezerFileAt(int(parent.Fd()), "cgroup.freeze", 1); err == nil {
		t.Fatal("oversized kernel control was accepted")
	}
	for _, bound := range []int{-1, 0, vmFreezerReadLimit + 1} {
		if _, err := readVMFreezerFileAt(int(parent.Fd()), "cgroup.freeze", bound); err == nil {
			t.Fatal("invalid kernel control read bound", bound)
		}
	}
}

func TestVMFreezerDetectsRenamedOrReplacedDirectory(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "owned")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	directory, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer directory.Close()
	if err := verifyVMFreezerDirectory(int(directory.Fd()), path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := verifyVMFreezerDirectory(int(directory.Fd()), path); err == nil {
		t.Fatal("replacement directory was adopted by a pinned owner")
	}
}

func TestVMFreezerLeaseRejectsLinksAndOversizedInput(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "lease.json")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", vmFreezerReadLimit+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readVMFreezerLease(path); err == nil {
		t.Fatal("oversized lease accepted")
	}
	link := filepath.Join(directory, "linked.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readVMFreezerLease(link); err == nil {
		t.Fatal("lease link followed")
	}
}

func TestVMFreezerRejectsControllerAsTargetBeforeOpeningCgroup(t *testing.T) {
	lease := processLease{Protocol: "osv-sandbox-lease/v1", InstanceID: "job-0123456789abcdef01234567-1", PID: os.Getpid(), StartTimeTicks: 1, CreatedAt: time.Now().UTC()}
	attempted, err := setOwnedVMCgroupFrozen(context.Background(), &JailerConfig{CgroupVersion: 2, ParentCgroup: "unit-unused"}, "/unused/"+lease.InstanceID, lease, true)
	if attempted || err == nil || !strings.Contains(err.Error(), "invalid owned VM") {
		t.Fatal("controller could be selected as freeze target", attempted, err)
	}
}
