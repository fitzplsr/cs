package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/testkit"
)

func TestInitCreatesProgressAndVault(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cfg := app.Config{
		Root:   root,
		Stdout: &stdout,
		Stderr: &stderr,
		Now:    func() time.Time { return time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC) },
	}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"init"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("init returned error: %v\nstderr=%s", err, stderr.String())
	}

	for _, path := range []string{
		"progress/state.yml",
		"vault/00_Dashboard/Course Dashboard.md",
		"vault/01_Modules",
		"vault/02_Tasks",
		"vault/09_Reviews",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Fatalf("%s was not created: %v", path, err)
		}
	}
	if got := stdout.String(); !strings.Contains(got, "Initialized cs-progress-tracker") {
		t.Fatalf("stdout = %q", got)
	}
}

func TestDependencyWarningsSkipHostToolsInDockerRuntime(t *testing.T) {
	got := dependencyWarningNames(true)
	for _, name := range got {
		if name == "docker" || name == "gh" {
			t.Fatalf("docker runtime warnings should not include %q: %#v", name, got)
		}
	}
	for _, want := range []string{"g++", "go", "python3", "node", "npm"} {
		if !containsString(got, want) {
			t.Fatalf("docker runtime warnings missing %q: %#v", want, got)
		}
	}
}

func TestDependencyWarningsIncludeHostToolsOutsideDocker(t *testing.T) {
	got := dependencyWarningNames(false)
	for _, want := range []string{"docker", "gh"} {
		if !containsString(got, want) {
			t.Fatalf("host warnings missing %q: %#v", want, got)
		}
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
