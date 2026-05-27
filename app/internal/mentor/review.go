package mentor

import (
	"fmt"
	"os"
	"path/filepath"

	"cs-progress-tracker/app/internal/progress"
	"gopkg.in/yaml.v3"
)

type Review struct {
	ModuleID string `yaml:"module_id"`
	Status   string `yaml:"status"`
	Score    int    `yaml:"score"`
}

func ApplyReview(root string, state *progress.State, review Review) error {
	moduleState, ok := state.Modules[review.ModuleID]
	if !ok {
		return fmt.Errorf("module %s not found in progress state", review.ModuleID)
	}
	switch review.Status {
	case progress.ModuleAccepted, progress.ModuleNeedsChanges, progress.ModuleFailed, progress.ModuleRedo:
		moduleState.Status = review.Status
	default:
		return fmt.Errorf("unsupported mentor status %s", review.Status)
	}
	score := review.Score
	moduleState.Score = &score
	state.Modules[review.ModuleID] = moduleState
	dir := filepath.Join(root, "progress", "mentor-reviews")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(review)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, review.ModuleID+".yml"), data, 0o644); err != nil {
		return err
	}
	return progress.Save(root, state)
}
