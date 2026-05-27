package progress

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"cs-progress-tracker/app/internal/course"
	"gopkg.in/yaml.v3"
)

func Load(root string) (*State, error) {
	data, err := os.ReadFile(statePath(root))
	if err != nil {
		return nil, fmt.Errorf("read progress state: %w", err)
	}
	var state State
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("parse progress state: %w", err)
	}
	if state.Modules == nil {
		state.Modules = map[string]ModuleState{}
	}
	return &state, nil
}

func LoadOrInit(root string, manifest *course.Manifest, now time.Time) (*State, bool, error) {
	if state, err := Load(root); err == nil {
		return state, false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	state := NewState(manifest)
	if err := Save(root, state); err != nil {
		return nil, false, err
	}
	return state, true, nil
}

func NewState(manifest *course.Manifest) *State {
	state := &State{
		CourseID: manifest.CourseID,
		Student: Student{
			Name:   manifest.Student.Name,
			GitHub: manifest.Student.GitHub,
		},
		Modules: map[string]ModuleState{},
	}
	for index, module := range manifest.Modules {
		status := ModuleLocked
		if index == 0 || len(module.Prerequisites) == 0 {
			status = ModuleAvailable
		}
		if state.CurrentModule == "" {
			state.CurrentModule = module.ID
		}
		tasks := map[string]TaskState{}
		for _, task := range module.Tasks {
			tasks[task.ID] = TaskState{Status: TaskTodo, MentorStatus: "pending"}
		}
		state.Modules[module.ID] = ModuleState{Status: status, Tasks: tasks}
	}
	return state
}

func Save(root string, state *State) error {
	if err := os.MkdirAll(filepath.Join(root, "progress"), 0o755); err != nil {
		return fmt.Errorf("create progress directory: %w", err)
	}
	data, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal progress state: %w", err)
	}
	path := statePath(root)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temporary progress state: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace progress state: %w", err)
	}
	return nil
}

func statePath(root string) string {
	return filepath.Join(root, "progress", "state.yml")
}
