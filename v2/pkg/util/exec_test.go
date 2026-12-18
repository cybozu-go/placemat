package util

import (
	"context"
	"errors"
	"os/exec"
	"testing"
)

func TestCommandOutput(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		out, err := CommandOutput(context.Background(), "sh", "-c", "printf hello")
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != "hello" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("failure with stderr", func(t *testing.T) {
		t.Parallel()

		// "secret" is passed as $0 and must not appear in the error message.
		out, err := CommandOutput(context.Background(), "sh", "-c", "printf partial; echo ' permission denied ' >&2; exit 3", "secret")
		if err == nil {
			t.Fatal("error is expected")
		}
		if err.Error() != "sh: exit status 3: permission denied" {
			t.Errorf("unexpected error message: %q", err.Error())
		}
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatalf("exec.ExitError is expected: %v", err)
		}
		if string(out) != "partial" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("failure without stderr", func(t *testing.T) {
		t.Parallel()

		_, err := CommandOutput(context.Background(), "sh", "-c", "exit 1")
		if err == nil {
			t.Fatal("error is expected")
		}
		if err.Error() != "sh: exit status 1" {
			t.Errorf("unexpected error message: %q", err.Error())
		}
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatalf("exec.ExitError is expected: %v", err)
		}
	})
}
