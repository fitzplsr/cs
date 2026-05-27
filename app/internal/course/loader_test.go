package course

import (
	"os"
	"path/filepath"
	"testing"

	"cs-progress-tracker/app/internal/testkit"
)

func TestLoadCourseManifest(t *testing.T) {
	root := testkit.NewCourseRepo(t)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if manifest.CourseID != "cs-foundation-20w" {
		t.Fatalf("CourseID = %q", manifest.CourseID)
	}
	if got := len(manifest.Modules); got != 1 {
		t.Fatalf("modules len = %d, want 1", got)
	}
	task, ok := manifest.TaskByID("W01-T01")
	if !ok {
		t.Fatalf("TaskByID did not find W01-T01")
	}
	if task.Workspace != "workspace/linux/w01-dir-analyzer" {
		t.Fatalf("Workspace = %q", task.Workspace)
	}
	if task.Checks[0].Command != "bash -lc 'echo checked'" {
		t.Fatalf("Command = %q", task.Checks[0].Command)
	}
}

func TestLoadCourseManifestWithModuleFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "course", "modules"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	writeFile(t, filepath.Join(root, "course", "course.yml"), `course_id: cs-foundation-20w
version: 1
student:
  name: ""
  github: ""
settings:
  weekly_hours: 20
  default_branch: main
  progress_branch_prefix: task/
module_files:
  - modules/W00-setup.yml
`)
	writeFile(t, filepath.Join(root, "course", "modules", "W00-setup.yml"), `id: W00
title: "Подготовка среды"
week: 0
status: available
estimated_hours: 4
goals:
  - "Проверить рабочее окружение"
prerequisites: []
resources: []
tasks:
  - id: W00-T01
    title: "Environment sanity check"
    type: setup
    difficulty: core
    workspace: "workspace/setup/w00-environment"
    instructions: "Create the environment report"
    evidence:
      - path: "workspace/setup/w00-environment/environment.md"
    checks:
      - id: environment-report
        kind: command
        cwd: "."
        command: "bash scripts/checks/setup/w00-environment.sh"
        timeout_seconds: 10
    rubric:
      theory: 1
      practice: 2
      engineering: 1
`)

	manifest, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(manifest.Modules) != 1 {
		t.Fatalf("modules len = %d, want 1", len(manifest.Modules))
	}
	task, ok := manifest.TaskByID("W00-T01")
	if !ok {
		t.Fatalf("TaskByID did not find W00-T01")
	}
	if task.ModuleID != "W00" {
		t.Fatalf("ModuleID = %q, want W00", task.ModuleID)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}
