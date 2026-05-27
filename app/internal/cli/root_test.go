package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
)

func TestRootVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cfg := app.Config{
		Root:   t.TempDir(),
		Stdout: &stdout,
		Stderr: &stderr,
		Now:    func() time.Time { return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC) },
	}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"--version"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext returned error: %v", err)
	}

	if got := stdout.String(); !strings.Contains(got, "csctl dev") {
		t.Fatalf("stdout = %q, want version output", got)
	}
	if got := stderr.String(); got != "" {
		t.Fatalf("stderr = %q, want empty stderr", got)
	}
}
