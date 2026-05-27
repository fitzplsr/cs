export type DashboardView = {
  title: string
  current_module: string
  modules: ModuleView[]
  active_tasks: TaskView[]
  failed_tasks: TaskView[]
  pending_review: TaskView[]
}

export type ModuleView = {
  id: string
  title: string
  week: number
  status: string
  status_label: string
  goals: string[]
  prerequisites: string[]
  lessons?: LessonSummary[]
  quizzes?: QuizSummary[]
  resources: ResourceView[]
  tasks: TaskView[]
  estimated_hours?: number
}

export type LessonSummary = {
  id: string
  title: string
  path: string
  estimated_minutes: number
}

export type LessonContent = {
  id: string
  module_id: string
  title: string
  content: string
}

export type QuizSummary = {
  id: string
  title: string
  path: string
  passing_score: number
}

export type QuizView = {
  id: string
  module_id: string
  title: string
  passing_score: number
  questions: QuizQuestion[]
}

export type QuizQuestion = {
  id: string
  prompt: string
  type: string
  options: QuizOption[]
}

export type QuizOption = {
  id: string
  text: string
}

export type QuizResult = {
  quiz_id: string
  score: number
  total: number
  passed: boolean
  message: string
  submitted_at?: string
  answers: QuizAnswerResult[]
}

export type QuizAnswerResult = {
  question_id: string
  selected?: string
  correct: boolean
  expected?: string
  explanation?: string
}

export type ResourceView = {
  title: string
  type: string
  lang: string
  url: string
}

export type TaskView = {
  id: string
  title: string
  module_id: string
  module_title: string
  status: string
  status_label: string
  difficulty: string
  workspace: string
  instructions?: string
  evidence?: string[]
  checks?: CheckView[]
  last_check_run?: string
  attempts: number
}

export type CheckView = {
  id: string
  kind: string
  cwd: string
  command: string
}

export type ActionMessage = {
  message?: string
  path?: string
  concept_path?: string
  task_path?: string
}

export type CourseSyncPreview = {
  current_branch: string
  upstream_branch: string
  changed_files: string[]
  message: string
}

export type RelatedLearningLine = {
  line: {
    id: string
    title: string
  }
  previous: LearningLineNode[]
  current: LearningLineNode
  future: LearningLineNode[]
}

export type LearningLineNode = {
  id: string
  title: string
  module_id: string
  task_ids: string[]
}
