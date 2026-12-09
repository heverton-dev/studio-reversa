//go:build windows

package extrator

import (
	"context"
	"os/exec"
	"syscall"
)

const winCreateNoWindow = 0x08000000

func cmdSemJanelaContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: winCreateNoWindow,
	}
	return cmd
}
