package gitops

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCourseSyncPreviewRefusesDirtyWorkingTree(t *testing.T) {
	root := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "vault-note.md"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	_, err := PreviewCourseSync(root, "main")
	if err == nil || !strings.Contains(err.Error(), "working tree is dirty") {
		t.Fatalf("err = %v, want dirty tree error", err)
	}
}

func TestCourseSyncPreviewReportsCurrentBranch(t *testing.T) {
	root := initGitRepo(t)

	preview, err := PreviewCourseSync(root, "main")
	if err != nil {
		t.Fatalf("PreviewCourseSync returned error: %v", err)
	}

	if preview.CurrentBranch != "main" {
		t.Fatalf("current branch = %q, want main", preview.CurrentBranch)
	}
	if preview.Message != "Предпросмотр синхронизации курса готов" {
		t.Fatalf("message = %q", preview.Message)
	}
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.email", "test@example.local")
	runGit(t, root, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("base\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "base")
	return root
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
