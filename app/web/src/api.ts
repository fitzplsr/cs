import type {
  ActionMessage,
  CourseSyncPreview,
  DashboardView,
  LessonContent,
  QuizResult,
  QuizView,
  RelatedLearningLine,
  TaskView
} from './types'

export class ApiError extends Error {
  code: string

  constructor(message: string, code = 'api_error') {
    super(message)
    this.name = 'ApiError'
    this.code = code
  }
}

export async function loadDashboard(): Promise<DashboardView> {
  return request<DashboardView>('/api/dashboard')
}

export async function startTask(taskID: string): Promise<TaskView> {
  return request<TaskView>(`/api/tasks/${encodeURIComponent(taskID)}/start`, { method: 'POST' })
}

export async function runTaskCheck(taskID: string): Promise<ActionMessage> {
  return request<ActionMessage>(`/api/tasks/${encodeURIComponent(taskID)}/check`, { method: 'POST' })
}

export async function generateReport(moduleID: string): Promise<ActionMessage> {
  return request<ActionMessage>(`/api/modules/${encodeURIComponent(moduleID)}/report`, { method: 'POST' })
}

export async function submitTask(taskID: string): Promise<ActionMessage> {
  return request<ActionMessage>(`/api/tasks/${encodeURIComponent(taskID)}/submit`, { method: 'POST' })
}

export async function loadLesson(lessonID: string): Promise<LessonContent> {
  return request<LessonContent>(`/api/lessons/${encodeURIComponent(lessonID)}`)
}

export async function loadQuiz(quizID: string): Promise<QuizView> {
  return request<QuizView>(`/api/quizzes/${encodeURIComponent(quizID)}`)
}

export async function submitQuiz(quizID: string, answers: Record<string, string>): Promise<QuizResult> {
  return request<QuizResult>(`/api/quizzes/${encodeURIComponent(quizID)}/submit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answers })
  })
}

export async function addTaskComment(taskID: string, text: string): Promise<ActionMessage> {
  return request<ActionMessage>(`/api/tasks/${encodeURIComponent(taskID)}/comments`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ text })
  })
}

export async function addTaskSource(taskID: string, title: string, url: string, note: string): Promise<ActionMessage> {
  return request<ActionMessage>(`/api/tasks/${encodeURIComponent(taskID)}/sources`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, url, note })
  })
}

export async function loadLearningLines(taskID: string): Promise<{ related: RelatedLearningLine | null }> {
  return request<{ related: RelatedLearningLine | null }>(`/api/learning-lines?task_id=${encodeURIComponent(taskID)}`)
}

export async function previewCourseSync(): Promise<CourseSyncPreview> {
  return request<CourseSyncPreview>('/api/git/course-sync')
}

export async function applyCourseSync(): Promise<CourseSyncPreview> {
  return request<CourseSyncPreview>('/api/git/course-sync', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ confirm: true })
  })
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, init)
  const body = await response.json().catch(() => null)
  if (!response.ok) {
    const message = body?.error?.message || 'Не удалось выполнить запрос'
    const code = body?.error?.code || 'api_error'
    throw new ApiError(message, code)
  }
  return body as T
}
