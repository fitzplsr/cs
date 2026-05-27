package testkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func NewCourseRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "course"))
	mkdir(t, filepath.Join(root, "workspace", "linux", "w01-dir-analyzer"))
	write(t, filepath.Join(root, "course", "course.yml"), sampleCourseYAML())
	cmd := exec.Command("git", "init")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v\n%s", err, out)
	}
	return root
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) failed: %v", path, err)
	}
}

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) failed: %v", path, err)
	}
}

func sampleCourseYAML() string {
	return `course_id: cs-foundation-20w
version: 1
student:
  name: "Student"
  github: "student"
settings:
  weekly_hours: 20
  default_branch: main
  progress_branch_prefix: task/
modules:
  - id: W01
    title: "Linux, terminal, Git"
    week: 1
    status: locked
    estimated_hours: 20
    goals:
      - "Use terminal confidently"
    prerequisites: []
    resources:
      - title: "Yandex Linux Handbook"
        type: handbook
        lang: ru
        url: "https://education.yandex.ru/handbook/linux"
    tasks:
      - id: W01-T01
        title: "Directory analyzer bash script"
        type: code
        difficulty: core
        workspace: "workspace/linux/w01-dir-analyzer"
        instructions: "Write a bash script that analyzes files in a directory"
        evidence:
          - path: "workspace/linux/w01-dir-analyzer/analyze.sh"
          - path: "vault/02_Tasks/W01-T01.md"
        checks:
          - id: smoke
            kind: command
            cwd: "workspace/linux/w01-dir-analyzer"
            command: "bash -lc 'echo checked'"
            timeout_seconds: 5
        rubric:
          theory: 2
          practice: 3
          engineering: 2
`
}
