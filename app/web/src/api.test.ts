import { describe, expect, it, vi } from 'vitest'
import { ApiError, request, startTask } from './api'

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
})
