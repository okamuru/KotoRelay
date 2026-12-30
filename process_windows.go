package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"os/exec"
	"syscall"
	"unsafe"
)

func prepare(c *exec.Cmd, m string) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
func afterStart(c *exec.Cmd, m string) {
	if m != "game" {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, uint32(c.Process.Pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	windows.SetPriorityClass(h, windows.BELOW_NORMAL_PRIORITY_CLASS)
	state := [3]uint32{1, 1, 1}
	windows.NewLazySystemDLL("kernel32.dll").NewProc("SetProcessInformation").Call(uintptr(h), 4, uintptr(unsafe.Pointer(&state)), unsafe.Sizeof(state))
}

func launchDenied(err error) bool {
	return errors.Is(err, windows.ERROR_INVALID_IMAGE_HASH) ||
		errors.Is(err, windows.ERROR_SYSTEM_INTEGRITY_POLICY_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DISABLED_BY_POLICY) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED) ||
		errors.Is(err, windows.ERROR_VIRUS_INFECTED)
}
