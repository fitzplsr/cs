package progress

import "cs-progress-tracker/app/internal/course"

func UnlockAvailableModules(state *State, manifest *course.Manifest) {
	for _, module := range manifest.Modules {
		moduleState := state.Modules[module.ID]
		if moduleState.Status != ModuleLocked {
			continue
		}
		if prerequisitesAccepted(state, module.Prerequisites) {
			moduleState.Status = ModuleAvailable
			state.Modules[module.ID] = moduleState
		}
	}
}

func prerequisitesAccepted(state *State, prerequisites []string) bool {
	for _, prerequisite := range prerequisites {
		if state.Modules[prerequisite].Status != ModuleAccepted {
			return false
		}
	}
	return true
}
