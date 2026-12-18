package util

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// CommandOutput runs the command and returns its standard output.
//
// If the command fails, the returned error wraps the original error and
// contains the command name and its standard error, if any.
// The arguments are not included in the error because they may contain
// sensitive values.
func CommandOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && len(exitErr.Stderr) > 0 {
			return out, fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return out, fmt.Errorf("%s: %w", name, err)
	}
	return out, nil
}
