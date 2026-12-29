//go:build windows

package server

import (
	"os/exec"
	"syscall"
	"testing"
	"unsafe"
)

func TestAssignToJobPutsProcessInKillOnCloseJob(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/c", "ping -n 30 127.0.0.1 >nul")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	assignToJob(cmd.Process)

	h := getJobHandle()
	if h == 0 {
		t.Fatal("job handle is 0; job creation or configuration failed")
	}

	// Verify IsProcessInJob reports the child belongs to our job object.
	k32 := syscall.NewLazyDLL("kernel32.dll")
	isInJob := k32.NewProc("IsProcessInJob")
	openProc := k32.NewProc("OpenProcess")
	ph, _, _ := openProc.Call(0x1000, 0, uintptr(cmd.Process.Pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if ph == 0 {
		t.Fatal("OpenProcess failed")
	}
	defer syscall.CloseHandle(syscall.Handle(ph))

	var inJob int32
	r, _, _ := isInJob.Call(ph, uintptr(h), uintptr(unsafe.Pointer(&inJob)))
	if r == 0 || inJob == 0 {
		t.Fatal("child process is not in the job object")
	}
}
