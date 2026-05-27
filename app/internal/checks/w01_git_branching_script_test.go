package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestW01GitBranchingScriptChecksRealRepository(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	script := filepath.Join(repoRoot, "scripts", "checks", "linux", "w01-git-branching.sh")
	workspace := filepath.Join(t.TempDir(), "workspace", "linux", "w01-git-branching")
	workRepo := filepath.Join(workspace, "repo")
	mkdirCheck(t, workRepo)

	runGitCheck(t, workRepo, "init", "-b", "main")
	runGitCheck(t, workRepo, "config", "user.email", "student@example.local")
	runGitCheck(t, workRepo, "config", "user.name", "Student")
	writeCheckFile(t, filepath.Join(workRepo, "notes.md"), "working tree\nindex\ncommit\n")
	runGitCheck(t, workRepo, "add", "notes.md")
	runGitCheck(t, workRepo, "commit", "-m", "add git notes")
	runGitCheck(t, workRepo, "checkout", "-b", "feature/git-notes")
	writeCheckFile(t, filepath.Join(workRepo, "notes.md"), "working tree\nindex\ncommit\nbranch\nmerge\n")
	runGitCheck(t, workRepo, "add", "notes.md")
	runGitCheck(t, workRepo, "commit", "-m", "expand git notes")
	runGitCheck(t, workRepo, "checkout", "main")
	writeCheckFile(t, filepath.Join(workRepo, "release.md"), "release checklist\n")
	runGitCheck(t, workRepo, "add", "release.md")
	runGitCheck(t, workRepo, "commit", "-m", "add release checklist")
	runGitCheck(t, workRepo, "merge", "--no-ff", "feature/git-notes", "-m", "merge git notes")

	cmd := exec.Command("bash", script)
	cmd.Dir = workspace
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("checker failed: %v\n%s", err, out)
	}
}

func mkdirCheck(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) returned error: %v", path, err)
	}
}

func writeCheckFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}

func runGitCheck(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
