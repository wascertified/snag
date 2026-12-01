//go:build linux

package winapi

import (
	"os"
	"os/exec"
	"testing"
)

func TestTreeUsageIncludesChildren(t *testing.T) {
	_, selfMem, err := ProcessUsage(os.Getpid())
	if err != nil || selfMem == 0 {
		t.Fatalf("ProcessUsage self failed: mem=%d err=%v", selfMem, err)
	}
	cmd := exec.Command("sleep", "2")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()
	cpuMap, totalMem := TreeUsage(os.Getpid())
	if _, ok := cpuMap[os.Getpid()]; !ok {
		t.Fatalf("missing self pid in TreeUsage")
	}
	if _, ok := cpuMap[cmd.Process.Pid]; !ok {
		t.Fatalf("missing child pid %d in TreeUsage", cmd.Process.Pid)
	}
	if totalMem < selfMem {
		t.Fatalf("TreeUsage mem %d < self mem %d", totalMem, selfMem)
	}
}
