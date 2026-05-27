import { describe, expect, it, vi } from 'vitest'
import { ApiError, loadLesson, loadQuiz, request, startTask, submitQuiz } from './api'

describe('api client', () => {
  it('normalizes API errors', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({
        ok: false,
        json: async () => ({ error: { message: 'Модуль заблокирован', code: 'invalid_state' } })
      }))
    )

    await expect(request('/api/tasks/W02-T01/start')).rejects.toMatchObject({
      message: 'Модуль заблокирован',
      code: 'invalid_state'
    })
  })

  it('posts task start action', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: true,
      json: async () => ({ id: 'W01-T01', status: 'in_progress' })
    }))
    vi.stubGlobal('fetch', fetchMock)

    await startTask('W01-T01')

    expect(fetchMock).toHaveBeenCalledWith('/api/tasks/W01-T01/start', { method: 'POST' })
  })

  it('loads lesson and quiz resources', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: true,
      json: async () => ({ id: 'W01-L01' })
    }))
    vi.stubGlobal('fetch', fetchMock)

    await loadLesson('W01-L01')
    await loadQuiz('W01-Q01')

    expect(fetchMock).toHaveBeenNthCalledWith(1, '/api/lessons/W01-L01', undefined)
    expect(fetchMock).toHaveBeenNthCalledWith(2, '/api/quizzes/W01-Q01', undefined)
  })

  it('submits quiz answers from UI state', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: true,
      json: async () => ({ quiz_id: 'W01-Q01', score: 2, total: 2, passed: true })
    }))
    vi.stubGlobal('fetch', fetchMock)

    await submitQuiz('W01-Q01', { q1: 'b', q2: 'a' })

    expect(fetchMock).toHaveBeenCalledWith('/api/quizzes/W01-Q01/submit', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ answers: { q1: 'b', q2: 'a' } })
    })
  })
})
