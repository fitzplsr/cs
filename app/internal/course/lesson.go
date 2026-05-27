package course

import (
	"fmt"
	"os"
	"path/filepath"
)

func (m *Manifest) LessonByID(id string) (Lesson, Module, bool) {
	for _, module := range m.Modules {
		for _, lesson := range module.Lessons {
			if lesson.ID == id {
				return lesson, module, true
			}
		}
	}
	return Lesson{}, Module{}, false
}

func LoadLessonContent(root string, lesson Lesson) (string, error) {
	path, err := courseFilePath(root, lesson.Path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read lesson %s: %w", lesson.ID, err)
	}
	return string(data), nil
}

func courseFilePath(root string, rel string) (string, error) {
	base := filepath.Clean(filepath.Join(root, "course"))
	path := filepath.Clean(filepath.Join(base, rel))
	relative, err := filepath.Rel(base, path)
	if err != nil {
		return "", fmt.Errorf("resolve course path %q: %w", rel, err)
	}
	if relative == "." || relative == ".." || len(relative) >= 3 && relative[:3] == ".."+string(filepath.Separator) {
		return "", fmt.Errorf("course path escapes course directory: %s", rel)
	}
	return path, nil
}
