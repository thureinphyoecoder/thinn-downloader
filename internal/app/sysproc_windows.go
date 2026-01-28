//go:build windows

package app

import (
	"os/exec"
	"syscall"
)

func setupWindowsSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000008, // DETACHED_PROCESS
	}
}
