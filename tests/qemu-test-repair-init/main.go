// qemu-test-repair-init reruns an explicit set of failed Go tests in an isolated
// guest, preserving successful tests from the original frozen executable.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

type group struct {
	Name   string   `json:"name"`
	Binary string   `json:"binary"`
	Cases  []string `json:"cases"`
}

func qualify() bool {
	for _, m := range [][4]string{{"devtmpfs", "/dev", "devtmpfs", ""}, {"proc", "/proc", "proc", ""}, {"tmpfs", "/tmp", "tmpfs", "size=192m,mode=1777"}} {
		if os.MkdirAll(m[1], 0o755) != nil || syscall.Mount(m[0], m[1], m[2], 0, m[3]) != nil {
			return false
		}
	}
	_ = os.Setenv("TMPDIR", "/tmp")
	command := exec.Command("/bin/busybox", "ip", "link", "set", "dev", "lo", "up")
	if output, err := command.CombinedOutput(); err != nil {
		fmt.Printf("FAIL loopback: %s %v\n", output, err)
		return false
	}
	data, err := os.ReadFile("/repair-plan.json")
	var groups []group
	if err != nil || json.Unmarshal(data, &groups) != nil || len(groups) == 0 {
		return false
	}
	for _, g := range groups {
		if len(g.Cases) == 0 {
			return false
		}
		parts := make([]string, len(g.Cases))
		for i, name := range g.Cases {
			parts[i] = regexp.QuoteMeta(name)
		}
		pattern := "^(" + strings.Join(parts, "|") + ")$"
		listing, err := exec.Command(g.Binary, "-test.list="+pattern).CombinedOutput()
		if err != nil {
			return false
		}
		actual := strings.Fields(strings.TrimSpace(string(listing)))
		sort.Strings(actual)
		sort.Strings(g.Cases)
		if strings.Join(actual, "\n") != strings.Join(g.Cases, "\n") {
			fmt.Println("FAIL repair-test-list", g.Name)
			return false
		}
		output, err := exec.Command(g.Binary, "-test.run="+pattern, "-test.v", "-test.count=1", "-test.timeout=120s").CombinedOutput()
		fmt.Print(string(output))
		if err != nil || strings.Contains(string(output), "--- SKIP:") {
			fmt.Println("FAIL repair", g.Name, err)
			return false
		}
		for _, name := range g.Cases {
			if !strings.Contains(string(output), "--- PASS: "+name+" (") {
				fmt.Println("FAIL repair-test-not-passed", name)
				return false
			}
		}
		fmt.Println("PASS", g.Name)
	}
	return true
}

func main() {
	if os.Getpid() != 1 || os.Geteuid() != 0 {
		os.Exit(2)
	}
	if qualify() {
		fmt.Println("ARM64_TEST_REPAIR_PASS")
	} else {
		fmt.Println("ARM64_TEST_REPAIR_FAIL")
	}
	syscall.Sync()
	_ = syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)
	select {}
}
