package progress

import (
	"testing"

	"cs-progress-tracker/app/internal/course"
)

func TestUnlockAvailableModulesMarksPrerequisitesAcceptedAsAvailable(t *testing.T) {
	manifest := &course.Manifest{Modules: []course.Module{
		{ID: "W00"},
		{ID: "W01", Prerequisites: []string{"W00"}},
	}}
	state := &State{Modules: map[string]ModuleState{
		"W00": {Status: ModuleAccepted},
		"W01": {Status: ModuleLocked},
	}}

	UnlockAvailableModules(state, manifest)

	if got := state.Modules["W01"].Status; got != ModuleAvailable {
		t.Fatalf("W01 status = %q, want %q", got, ModuleAvailable)
	}
}
