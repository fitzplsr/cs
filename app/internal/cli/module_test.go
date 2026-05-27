package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestModuleListShowsManifestModulesWithState(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"module", "list"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("module list returned error: %v", err)
	}

	out := stdout.String()
	for _, want := range []string{"W01", "Linux, terminal, Git", "available"} {
		if !strings.Contains(out, want) {
			t.Fatalf("module list output = %q, want %q", out, want)
		}
	}
}
