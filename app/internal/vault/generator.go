package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

func CreateBaseVault(root string, manifest *course.Manifest, state *progress.State) error {
	dirs := []string{
		"vault/00_Dashboard",
		"vault/01_Modules",
		"vault/02_Tasks",
		"vault/03_Projects",
		"vault/04_Knowledge_Base",
		"vault/05_Checkpoints",
		"vault/06_Algorithms",
		"vault/07_Math",
		"vault/08_System_Design",
		"vault/09_Reviews",
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	content := fmt.Sprintf(`---
type: dashboard
course_id: %s
current_module: %s
---

# CS Course Dashboard

## Current module

- %s

## Modules

%s
`, manifest.CourseID, state.CurrentModule, state.CurrentModule, moduleLinks(manifest))
	path := filepath.Join(root, "vault", "00_Dashboard", "Course Dashboard.md")
	return os.WriteFile(path, []byte(content), 0o644)
}

func moduleLinks(manifest *course.Manifest) string {
	var lines []string
	for _, module := range manifest.Modules {
		lines = append(lines, fmt.Sprintf("- [[%s]] %s", module.ID, module.Title))
	}
	return strings.Join(lines, "\n")
}
