// qemu-arm64-extensions runs the previously missing package checks, not the
// already qualified base suite. It is only safe as isolated guest PID1.
package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func run(argv ...string) bool {
	command := exec.Command(argv[0], argv[1:]...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		fmt.Println("FAIL extension-command:", err)
		return false
	}
	return true
}

func goGroup(name, binary, pattern string) bool {
	listing, err := exec.Command(binary, "-test.list="+pattern).CombinedOutput()
	if err != nil || !strings.Contains(string(listing), "Test") {
		fmt.Println("FAIL", name, "no matching tests")
		return false
	}
	if !run(binary, "-test.run="+pattern, "-test.v", "-test.count=1", "-test.timeout=120s") {
		fmt.Println("FAIL", name)
		return false
	}
	fmt.Println("PASS", name)
	return true
}

func setupWorkspace(root string) bool {
	for _, name := range []string{"crc32c_generic", "crc16", "mbcache", "jbd2", "ext4", "loop"} {
		data, err := os.ReadFile("/modules/" + name + ".ko")
		if err != nil {
			return false
		}
		params, _ := syscall.BytePtrFromString("")
		_, _, errno := syscall.Syscall(syscall.SYS_INIT_MODULE, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(params)))
		runtime.KeepAlive(data)
		runtime.KeepAlive(params)
		if errno != 0 && errno != syscall.EEXIST {
			return false
		}
	}
	file, err := os.Create("/guest-work.ext4")
	if err != nil {
		return false
	}
	err = file.Truncate(96 << 20)
	_ = file.Close()
	if err != nil || !run(filepath.Join(root, "lib/ld-linux-aarch64.so.1"), "--library-path", filepath.Join(root, "lib"), filepath.Join(root, "bin/mkfs.ext4"), "-q", "-F", "-O", "^has_journal", "/guest-work.ext4") {
		return false
	}
	if err = syscall.Mknod("/dev/loop0", syscall.S_IFBLK|0o600, 7<<8); err != nil && err != syscall.EEXIST {
		return false
	}
	loop, err := os.OpenFile("/dev/loop0", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer loop.Close()
	image, err := os.OpenFile("/guest-work.ext4", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer image.Close()
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, loop.Fd(), 0x4c00, image.Fd())
	if errno != 0 {
		return false
	}
	if err = os.Mkdir("/guest-work", 0o755); err != nil {
		return false
	}
	return syscall.Mount("/dev/loop0", "/guest-work", "ext4", syscall.MS_NOSUID|syscall.MS_NODEV, "") == nil
}

func main() {
	if os.Getpid() != 1 || os.Geteuid() != 0 {
		os.Exit(2)
	}
	ok := qualify()
	if ok {
		fmt.Println("ARM64_PACKAGE_EXTENSIONS_PASS")
	} else {
		fmt.Println("ARM64_PACKAGE_EXTENSIONS_FAIL")
	}
	syscall.Sync()
	_ = syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)
	select {}
}

func qualify() bool {
	for _, mount := range [][3]string{{"/dev", "devtmpfs", "devtmpfs"}, {"/proc", "proc", "proc"}, {"/sys", "sysfs", "sysfs"}} {
		_ = os.MkdirAll(mount[0], 0o755)
		if err := syscall.Mount(mount[1], mount[0], mount[2], 0, ""); err != nil {
			fmt.Println("FAIL extension-mount", err)
			return false
		}
	}
	for name, target := range map[string]string{"/dev/fd": "/proc/self/fd", "/dev/stdin": "/proc/self/fd/0", "/dev/stdout": "/proc/self/fd/1", "/dev/stderr": "/proc/self/fd/2"} {
		if err := os.Symlink(target, name); err != nil {
			return false
		}
	}
	interfaces, err := net.Interfaces()
	if err != nil || len(interfaces) != 1 || interfaces[0].Name != "lo" || !run("/bin/busybox", "ip", "link", "set", "dev", "lo", "up") {
		fmt.Println("FAIL extension-loopback-only")
		return false
	}
	if !run("/bin/osv-offline-release", "install", "-archive", "/release.tar", "-public-key", "/release.public", "-root", "/versions") {
		return false
	}
	entries, err := os.ReadDir("/versions")
	if err != nil || len(entries) != 1 {
		return false
	}
	root := filepath.Join("/versions", entries[0].Name())
	if !run("/bin/installed-api-probe", "-root", root, "-fixtures", "/mcp", "-work", "/installed-api", "-output", "/installed-result.json") {
		return false
	}
	data, err := os.ReadFile("/installed-result.json")
	var result struct {
		Passed bool     `json:"passed"`
		UID    int      `json:"actual_API_uid"`
		Cases  []string `json:"cases"`
	}
	if err != nil || json.Unmarshal(data, &result) != nil || !result.Passed || result.UID != 65534 || len(result.Cases) != 4 {
		return false
	}
	fmt.Println("INSTALLED_API_RESULT", string(data))
	for _, name := range result.Cases {
		fmt.Println("PASS", name)
	}
	if err = os.Mkdir("/host-tmp", 0o755); err != nil || syscall.Mount("tmpfs", "/host-tmp", "tmpfs", syscall.MS_NOSUID|syscall.MS_NODEV, "size=192m,mode=1777") != nil {
		return false
	}
	_ = os.Setenv("TMPDIR", "/host-tmp")
	ok := goGroup("host-native-grpc-transport", "/bin/grpc-tests", "^Test(Bridge|Codec)")
	ok = goGroup("host-refill-exit-classification", "/bin/host-tests", "^TestWarmRefill") && ok
	ok = goGroup("host-OSv-readonly-input-wire-profile", "/bin/host-tests", "^TestOSv(Input|LegacyTemplateRejectsInputs)") && ok
	ok = goGroup("host-workspace-artifacts", "/bin/host-tests", "^TestSessionArtifact") && ok
	ok = goGroup("host-native-execution-pause", "/bin/host-tests", "^Test(SessionExecution|VMMControl|VMExecutionControl)") && ok
	if !setupWorkspace(root) {
		fmt.Println("FAIL extension-real-ext4-workspace")
		return false
	}
	_ = os.Setenv("TMPDIR", "/guest-work")
	listing, err := exec.Command("/bin/agent-tests", "--list", "artifacts::").CombinedOutput()
	if err != nil || !strings.Contains(string(listing), "artifacts::") || !run("/bin/agent-tests", "artifacts::", "--test-threads=1") {
		fmt.Println("FAIL guest-workspace-artifacts-ext4")
		return false
	}
	_ = os.Setenv("OSV_ARTIFACT_VM", "1")
	if !run("/bin/agent-tests", "--exact", "artifacts::tests::actual_vm_prepare_ack_one_shot_cross_filesystem_and_shutdown", "--ignored", "--test-threads=1", "--nocapture") {
		fmt.Println("FAIL guest-workspace-artifacts-private-mounts")
		return false
	}
	fmt.Println("PASS guest-workspace-artifacts-ext4")
	return ok
}
