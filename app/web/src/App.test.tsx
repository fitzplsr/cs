import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'

vi.stubGlobal(
  'fetch',
  vi.fn(async () => ({
    ok: true,
    json: async () => ({
      title: 'Панель курса',
      current_module: 'W01',
      modules: [
        {
          id: 'W01',
          title: 'Linux, терминал, Git',
          week: 1,
          status: 'active',
          status_label: 'активен',
          goals: ['Работать с Git'],
          prerequisites: ['W00'],
          resources: [],
          tasks: [
            {
              id: 'W01-T01',
              title: 'Directory analyzer bash script',
              module_id: 'W01',
              module_title: 'Linux, терминал, Git',
              status: 'todo',
              status_label: 'к выполнению',
              difficulty: 'core',
              workspace: 'workspace/linux/w01-dir-analyzer',
              attempts: 0
            }
          ]
        }
      ],
      active_tasks: [],
      failed_tasks: [],
      pending_review: []
    })
  }))
)

afterEach(() => {
  cleanup()
})

describe('App', () => {
  it('renders Russian dashboard labels and action buttons', async () => {
    render(<App />)

    expect(await screen.findByText('Панель курса')).toBeInTheDocument()
    expect(screen.getByText('Модули')).toBeInTheDocument()
    expect(screen.getByText('Начать задачу')).toBeInTheDocument()
    expect(screen.getByText('Запустить проверку')).toBeInTheDocument()
    expect(screen.getByText('Сформировать отчет')).toBeInTheDocument()
  })

  it('shows task context tabs and comment input', async () => {
    const user = userEvent.setup()
    render(<App />)

    expect(await screen.findByText('Панель курса')).toBeInTheDocument()
    expect(screen.getByText('Обзор')).toBeInTheDocument()

    await user.click(screen.getByText('Комментарии'))

    expect(screen.getByPlaceholderText('Новый комментарий к задаче')).toBeInTheDocument()
    expect(screen.getByText('Добавить комментарий')).toBeInTheDocument()
  })

  it('opens course sync preview panel', async () => {
    const user = userEvent.setup()
    render(<App />)

    expect(await screen.findByText('Панель курса')).toBeInTheDocument()
    await user.click(screen.getByText('Синхронизировать курс'))

    expect(screen.getByText('Предпросмотр синхронизации')).toBeInTheDocument()
    expect(screen.getByText('Показать предпросмотр')).toBeInTheDocument()
  })
})
