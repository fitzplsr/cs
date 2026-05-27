package checks

import (
	"path/filepath"
	"sort"
	"strings"

	"cs-progress-tracker/app/internal/course"
)

func TasksForChangedPaths(manifest *course.Manifest, changedPaths []string) []course.Task {
	seen := map[string]course.Task{}
	for _, module := range manifest.Modules {
		for _, task := range module.Tasks {
			if taskMatchesAnyPath(task, changedPaths) {
				seen[task.ID] = task
			}
		}
	}
	var ids []string
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	tasks := make([]course.Task, 0, len(ids))
	for _, id := range ids {
		tasks = append(tasks, seen[id])
	}
	return tasks
}

func taskMatchesAnyPath(task course.Task, changedPaths []string) bool {
	workspace := cleanSlash(task.Workspace)
	for _, path := range changedPaths {
		clean := cleanSlash(path)
		if workspace != "" && (clean == workspace || strings.HasPrefix(clean, workspace+"/")) {
			return true
		}
		for _, evidence := range task.Evidence {
			evidencePath := cleanSlash(evidence.Path)
			if clean == evidencePath {
				return true
			}
		}
	}
	return false
}

func cleanSlash(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}
