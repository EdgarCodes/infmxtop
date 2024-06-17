package command

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

type CommandResult struct {
	Retcode int
	Stdout  string
	Stderr  string
	Err     error
}

func RunCommand(command string, optTimeout ...int) CommandResult {
	var stdout, stderr bytes.Buffer

	// Setup timeout
	var timeout time.Duration = time.Duration(60) // 60 seconds default timeout
	if len(optTimeout) > 0 {
		timeout = time.Duration(optTimeout[0])
	}

	var ctx, cancel = context.WithTimeout(context.Background(), timeout*time.Second)
	defer cancel()

	var cmd = exec.CommandContext(ctx, "bash", "-c", command)

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	var err = cmd.Run()

	var exitCode int = 0

	if err != nil {
		var exitError, ok = err.(*exec.ExitError)

		if ok {
			if strings.Contains(exitError.Error(), "signal: killed") {
				err = errors.New("Command has been stopped due to timeout")
			} else {
				exitCode = exitError.ExitCode()
				err = nil // resetting error
			}
		} else {
			// another issue occured
			return CommandResult{Retcode: -1, Stdout: "", Stderr: "", Err: err}
		}
	}

	return CommandResult{Retcode: exitCode, Stdout: stdout.String(), Stderr: stderr.String(), Err: err}
}
