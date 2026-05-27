package course

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func Load(root string) (*Manifest, error) {
	path := filepath.Join(root, "course", "course.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read course manifest: %w", err)
	}
	var manifest Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse course manifest: %w", err)
	}
	if manifest.CourseID == "" {
		return nil, fmt.Errorf("course manifest has empty course_id")
	}
	if err := loadModuleFiles(root, &manifest); err != nil {
		return nil, err
	}
	if len(manifest.Modules) == 0 {
		return nil, fmt.Errorf("course manifest has no modules")
	}
	manifest.taskByID = map[string]Task{}
	for moduleIndex := range manifest.Modules {
		module := &manifest.Modules[moduleIndex]
		if module.ID == "" {
			return nil, fmt.Errorf("module at index %d has empty id", moduleIndex)
		}
		for taskIndex := range module.Tasks {
			task := module.Tasks[taskIndex]
			if task.ID == "" {
				return nil, fmt.Errorf("task at module %s index %d has empty id", module.ID, taskIndex)
			}
			task.ModuleID = module.ID
			task.ModuleTitle = module.Title
			task.ModuleWeek = module.Week
			if _, exists := manifest.taskByID[task.ID]; exists {
				return nil, fmt.Errorf("duplicate task id %s", task.ID)
			}
			manifest.taskByID[task.ID] = task
			module.Tasks[taskIndex] = task
		}
	}
	return &manifest, nil
}

func loadModuleFiles(root string, manifest *Manifest) error {
	for _, rel := range manifest.ModuleFiles {
		path := filepath.Join(root, "course", rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read module file %s: %w", rel, err)
		}
		var module Module
		if err := yaml.Unmarshal(data, &module); err != nil {
			return fmt.Errorf("parse module file %s: %w", rel, err)
		}
		manifest.Modules = append(manifest.Modules, module)
	}
	return nil
}
