package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
)

func TestServeCommandHelp(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRoot(app.Config{Root: t.TempDir(), Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now})
	cmd.SetArgs([]string{"serve", "--help"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("serve --help returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Start local web dashboard") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "--host") {
		t.Fatalf("stdout = %q, want --host flag", stdout.String())
	}
}
