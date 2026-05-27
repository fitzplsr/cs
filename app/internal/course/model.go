package course

type Manifest struct {
	CourseID    string   `yaml:"course_id"`
	Version     int      `yaml:"version"`
	Student     Student  `yaml:"student"`
	Settings    Settings `yaml:"settings"`
	Modules     []Module `yaml:"modules"`
	ModuleFiles []string `yaml:"module_files"`
	taskByID    map[string]Task
}

type Student struct {
	Name   string `yaml:"name"`
	GitHub string `yaml:"github"`
}

type Settings struct {
	WeeklyHours          int    `yaml:"weekly_hours"`
	DefaultBranch        string `yaml:"default_branch"`
	ProgressBranchPrefix string `yaml:"progress_branch_prefix"`
}

type Module struct {
	ID             string     `yaml:"id"`
	Title          string     `yaml:"title"`
	Week           int        `yaml:"week"`
	Status         string     `yaml:"status"`
	EstimatedHours int        `yaml:"estimated_hours"`
	Goals          []string   `yaml:"goals"`
	Prerequisites  []string   `yaml:"prerequisites"`
	Lessons        []Lesson   `yaml:"lessons"`
	Quizzes        []QuizRef  `yaml:"quizzes"`
	Resources      []Resource `yaml:"resources"`
	Tasks          []Task     `yaml:"tasks"`
}

type Lesson struct {
	ID               string `yaml:"id" json:"id"`
	Title            string `yaml:"title" json:"title"`
	Path             string `yaml:"path" json:"path"`
	EstimatedMinutes int    `yaml:"estimated_minutes" json:"estimated_minutes"`
}

type QuizRef struct {
	ID           string `yaml:"id" json:"id"`
	Title        string `yaml:"title" json:"title"`
	Path         string `yaml:"path" json:"path"`
	PassingScore int    `yaml:"passing_score" json:"passing_score"`
}

type Resource struct {
	Title string `yaml:"title"`
	Type  string `yaml:"type"`
	Lang  string `yaml:"lang"`
	URL   string `yaml:"url"`
}

type Task struct {
	ID           string         `yaml:"id"`
	Title        string         `yaml:"title"`
	Type         string         `yaml:"type"`
	Difficulty   string         `yaml:"difficulty"`
	Workspace    string         `yaml:"workspace"`
	Instructions string         `yaml:"instructions"`
	Evidence     []Evidence     `yaml:"evidence"`
	Checks       []Check        `yaml:"checks"`
	Rubric       map[string]int `yaml:"rubric"`
	ModuleID     string         `yaml:"-"`
	ModuleTitle  string         `yaml:"-"`
	ModuleWeek   int            `yaml:"-"`
}

type Evidence struct {
	Path string `yaml:"path"`
}

type Check struct {
	ID             string `yaml:"id"`
	Kind           string `yaml:"kind"`
	CWD            string `yaml:"cwd"`
	Command        string `yaml:"command"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

func (m *Manifest) TaskByID(id string) (Task, bool) {
	if m.taskByID == nil {
		return Task{}, false
	}
	task, ok := m.taskByID[id]
	return task, ok
}

func (m *Manifest) ModuleByID(id string) (Module, bool) {
	for _, module := range m.Modules {
		if module.ID == id {
			return module, true
		}
	}
	return Module{}, false
}
