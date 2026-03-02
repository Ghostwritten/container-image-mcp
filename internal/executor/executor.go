package executor

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// DefaultTimeout is the default timeout for CLI execution.
const DefaultTimeout = 5 * time.Minute

// Run executes a command and returns stdout, stderr, and error.
func Run(ctx context.Context, name string, args []string, opts *RunOpts) (stdout, stderr string, err error) {
	if opts == nil {
		opts = &RunOpts{}
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, name, args...)
	if len(opts.Env) > 0 {
		cmd.Env = opts.Env
	}
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}

	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()
	return strings.TrimSpace(outBuf.String()), strings.TrimSpace(errBuf.String()), err
}

// RunOpts holds options for Run.
type RunOpts struct {
	Timeout time.Duration
	Env     []string
	WorkDir string
}
