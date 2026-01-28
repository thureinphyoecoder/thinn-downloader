//go:build !windows

package app

import "os/exec"

func setupWindowsSysProcAttr(cmd *exec.Cmd) {
	// Linux/Mac မှာ ဘာမှလုပ်စရာမလိုလို့ အလွတ်ထားမယ်
}
