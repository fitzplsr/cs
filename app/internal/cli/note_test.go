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

func TestNoteNewConceptCreatesMarkdown(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	var stdout bytes.Buffer
	cfg := app.Config{Root: root, Stdout: &stdout, Stderr: &bytes.Buffer{}, Now: time.Now}

	cmd := NewRoot(cfg)
	cmd.SetArgs([]string{"note", "new", "concept", "Process", "--topic", "os"})
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("note returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "vault", "04_Knowledge_Base", "Process.md"))
	if err != nil {
		t.Fatalf("concept note was not written: %v", err)
	}
	if text := string(data); !strings.Contains(text, "type: concept") || !strings.Contains(text, "topic: os") {
		t.Fatalf("concept note = %q", text)
	}
}
