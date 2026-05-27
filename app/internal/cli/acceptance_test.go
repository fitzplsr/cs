package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/testkit"
)

func TestMVPAcceptanceFlow(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	now := func() time.Time { return time.Date(2026, 6, 3, 18, 22, 1, 0, time.UTC) }
	run := func(args ...string) {
		t.Helper()
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		cmd := NewRoot(app.Config{Root: root, Stdout: &stdout, Stderr: &stderr, Now: now})
		cmd.SetArgs(args)
		if err := cmd.ExecuteContext(context.Background()); err != nil {
			t.Fatalf("csctl %v failed: %v\nstdout=%s\nstderr=%s", args, err, stdout.String(), stderr.String())
		}
	}

	run("init")
	run("module", "start", "W01")
	run("task", "start", "W01-T01")
	run("check", "W01-T01", "--yes")
	run("report", "week", "W01")

	for _, path := range []string{
		"progress/state.yml",
		"progress/check-runs/2026-06-03T18-22-01Z-W01-T01.json",
		"progress/weekly-reports/W01.md",
		"vault/01_Modules/W01.md",
		"vault/02_Tasks/W01-T01 Directory analyzer bash script.md",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Fatalf("%s missing after acceptance flow: %v", path, err)
		}
	}
}
