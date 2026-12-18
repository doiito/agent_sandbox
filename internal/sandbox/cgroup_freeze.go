package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const vmFreezeTransitionTimeout = 2 * time.Second
const vmFreezerReadLimit = 4096

// vmFreezerControl keeps actuation separate from confirmation. attempted means
// a write may have reached the kernel; an error after that point cannot certify
// either execution state and must never trigger a blind inverse operation.
type vmFreezerControl struct {
	verify func() error
	read   func(string, int) ([]byte, error)
	write  func(bool) error
}

func setOwnedVMCgroupFrozen(ctx context.Context, jailer *JailerConfig, workdir string, expected processLease, frozen bool) (bool, error) {
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	instance := filepath.Base(workdir)
	if jailer == nil || jailer.CgroupVersion != 2 || !safeCgroupName(jailer.ParentCgroup) ||
		!filepath.IsAbs(workdir) || !validJobInstanceID(instance) || expected.InstanceID != instance ||
		expected.Protocol != "osv-sandbox-lease/v1" || expected.PID <= 1 || expected.PID == os.Getpid() || expected.StartTimeTicks == 0 || expected.CreatedAt.IsZero() {
		return false, errors.New("invalid owned VM freeze target")
	}
	path := filepath.Join("/sys/fs/cgroup", jailer.ParentCgroup, instance)
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return false, fmt.Errorf("open VM freeze directory: %w", err)
	}
	defer syscall.Close(fd)
	var fs syscall.Statfs_t
	if err = syscall.Fstatfs(fd, &fs); err != nil {
		return false, err
	}
	if fs.Type != 0x63677270 {
		return false, errors.New("VM freeze target is not cgroup v2")
	}
	control := vmFreezerControl{
		read:  func(name string, limit int) ([]byte, error) { return readVMFreezerFileAt(fd, name, limit) },
		write: func(value bool) error { return writeVMFreezeAt(fd, value) },
		verify: func() error {
			if err := verifyVMFreezerDirectory(fd, path); err != nil {
				return err
			}
			lease, err := readVMFreezerLease(filepath.Join(workdir, "lease.json"))
			if err != nil {
				return err
			}
			if !sameFreezerLease(expected, lease) {
				return errors.New("VM freeze lease changed")
			}
			ticks, state, err := readProcessStat(expected.PID)
			if err != nil || ticks != expected.StartTimeTicks || !strings.ContainsRune("RSDTtKWPI", rune(state)) {
				return errors.New("VM freeze process generation is not live")
			}
			if err = verifyDomainMemberAt(fd, expected.PID); err != nil {
				return err
			}
			data, err := readVMFreezerFileAt(fd, "cgroup.stat", vmFreezerReadLimit)
			if err != nil {
				return err
			}
			stats, err := parseVMFreezerValues(data)
			if err != nil {
				return err
			}
			if descendants, ok := stats["nr_descendants"]; !ok || descendants != 0 {
				return errors.New("VM freeze target is not a leaf cgroup")
			}
			return nil
		},
	}
	return control.apply(ctx, frozen)
}

func verifyVMFreezerDirectory(fd int, path string) error {
	var opened, current syscall.Stat_t
	if err := syscall.Fstat(fd, &opened); err != nil {
		return err
	}
	if err := syscall.Lstat(path, &current); err != nil {
		return err
	}
	if current.Mode&syscall.S_IFMT != syscall.S_IFDIR || opened.Dev != current.Dev || opened.Ino != current.Ino || opened.Nlink == 0 {
		return errors.New("VM freeze directory identity changed")
	}
	return nil
}

func readVMFreezerLease(path string) (processLease, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return processLease{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > vmFreezerReadLimit {
		return processLease{}, errors.New("invalid VM freeze lease file")
	}
	data, err := io.ReadAll(io.LimitReader(file, vmFreezerReadLimit+1))
	if err != nil || len(data) > vmFreezerReadLimit {
		return processLease{}, errors.New("VM freeze lease exceeds read bound")
	}
	var lease processLease
	if err := json.Unmarshal(data, &lease); err != nil || lease.Protocol != "osv-sandbox-lease/v1" {
		return processLease{}, errors.New("invalid VM freeze lease")
	}
	return lease, nil
}

func sameFreezerLease(a, b processLease) bool {
	return a.Protocol == b.Protocol && a.InstanceID == b.InstanceID && a.PID == b.PID &&
		a.StartTimeTicks == b.StartTimeTicks && a.CreatedAt.Equal(b.CreatedAt) &&
		a.VMID == b.VMID && a.PoolKey == b.PoolKey && a.Phase == b.Phase &&
		a.RequestID == b.RequestID && a.Tenant == b.Tenant
}

func (c vmFreezerControl) apply(ctx context.Context, frozen bool) (attempted bool, err error) {
	bounded, cancel := context.WithTimeout(ctx, vmFreezeTransitionTimeout)
	defer cancel()
	if c.verify == nil || c.read == nil || c.write == nil {
		return false, errors.New("incomplete VM freeze control")
	}
	if err = bounded.Err(); err != nil {
		return false, err
	}
	if err = c.verify(); err != nil {
		return false, err
	}
	if err = bounded.Err(); err != nil {
		return false, err
	}
	// Do not create a control file or treat a successful write as completion.
	if err = c.write(frozen); err != nil {
		return true, err
	}
	wanted := "0\n"
	if frozen {
		wanted = "1\n"
	}
	ticker := time.NewTicker(2 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err = bounded.Err(); err != nil {
			return true, err
		}
		requested, err := c.read("cgroup.freeze", 64)
		if err != nil {
			return true, err
		}
		if string(requested) != wanted {
			return true, errors.New("VM freeze request changed during confirmation")
		}
		data, err := c.read("cgroup.events", vmFreezerReadLimit)
		if err != nil {
			return true, err
		}
		values, err := parseVMFreezerValues(data)
		if err != nil {
			return true, err
		}
		populated, exists := values["populated"]
		confirmed, hasState := values["frozen"]
		if !exists || populated != 1 || !hasState || confirmed > 1 {
			return true, errors.New("VM freeze target has invalid or empty events")
		}
		if confirmed == 1 && frozen || confirmed == 0 && !frozen {
			if err = c.verify(); err != nil {
				return true, err
			}
			if err = bounded.Err(); err != nil {
				return true, err
			}
			return true, nil
		}
		select {
		case <-bounded.Done():
			return true, bounded.Err()
		case <-ticker.C:
		}
	}
}

func parseVMFreezerValues(data []byte) (map[string]uint64, error) {
	if len(data) == 0 || len(data) > vmFreezerReadLimit || data[len(data)-1] != '\n' {
		return nil, errors.New("invalid VM freeze kernel values")
	}
	values := make(map[string]uint64)
	for _, line := range strings.Split(string(data[:len(data)-1]), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 2 || len(parts[0]) > 64 {
			return nil, errors.New("malformed VM freeze kernel field")
		}
		value, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil || strconv.FormatUint(value, 10) != parts[1] {
			return nil, errors.New("invalid VM freeze kernel counter")
		}
		if _, exists := values[parts[0]]; exists {
			return nil, errors.New("duplicate VM freeze kernel field")
		}
		values[parts[0]] = value
	}
	return values, nil
}

func readVMFreezerFileAt(directory int, name string, limit int) ([]byte, error) {
	if (name != "cgroup.freeze" && name != "cgroup.events" && name != "cgroup.stat") || limit < 1 || limit > vmFreezerReadLimit {
		return nil, errors.New("invalid VM freeze control read")
	}
	return readBoundedCgroupFileAt(directory, name, limit)
}

func writeVMFreezeAt(directory int, frozen bool) error {
	fd, err := syscall.Openat(directory, "cgroup.freeze", syscall.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	data := []byte("0\n")
	if frozen {
		data[0] = '1'
	}
	for {
		n, err := syscall.Write(fd, data)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		if n != len(data) {
			return errors.New("short VM freeze control write")
		}
		return nil
	}
}
