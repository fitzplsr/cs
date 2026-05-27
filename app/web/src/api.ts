import type { DashboardView } from './types'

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
