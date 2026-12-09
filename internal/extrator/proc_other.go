//go:build !windows

package extrator

import (
	"context"
	"os/exec"
)

func cmdSemJanelaContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, arg...)
}
