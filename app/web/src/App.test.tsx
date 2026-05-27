import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const dashboardPayload = {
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
      lessons: [
        {
          id: 'W01-L01',
          title: 'Терминал и файлы',
          path: 'lessons/W01/01-terminal-and-files.md',
          estimated_minutes: 35
        }
      ],
      quizzes: [
        {
          id: 'W01-Q01',
          title: 'Проверка теории W01',
          path: 'quizzes/W01-linux-git.yml',
          passing_score: 2
        }
      ],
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
}

function jsonResponse(body: unknown) {
  return {
    ok: true,
    json: async () => body
  }
}

function installFetchMock() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input)
      if (path === '/api/dashboard') {
        return jsonResponse(dashboardPayload)
      }
      if (path === '/api/lessons/W01-L01') {
        return jsonResponse({
          id: 'W01-L01',
          module_id: 'W01',
          title: 'Терминал и файлы',
          content: '# Терминал и файлы\n\nОсновной материал W01.'
        })
      }
      if (path === '/api/quizzes/W01-Q01') {
        return jsonResponse({
          id: 'W01-Q01',
          module_id: 'W01',
          title: 'Проверка теории W01',
          passing_score: 2,
          questions: [
            {
              id: 'q1',
              prompt: 'Что попадает в commit?',
              type: 'single_choice',
              options: [
                { id: 'a', text: 'Все файлы рабочей директории' },
                { id: 'b', text: 'Снимок index' }
              ]
            },
            {
              id: 'q2',
              prompt: 'Что показывает git status?',
              type: 'single_choice',
              options: [
                { id: 'a', text: 'Состояние working tree и index' },
                { id: 'b', text: 'Только историю коммитов' }
              ]
            }
          ]
        })
      }
      if (path === '/api/quizzes/W01-Q01/submit') {
        return jsonResponse({
          quiz_id: 'W01-Q01',
          score: 2,
          total: 2,
          passed: true,
          message: 'Тест пройден',
          answers: [
            { question_id: 'q1', selected: 'b', correct: true, expected: 'b', explanation: 'Commit фиксирует index.' },
            { question_id: 'q2', selected: 'a', correct: true, expected: 'a', explanation: 'git status показывает состояние.' }
          ]
        })
      }
      return jsonResponse({})
    })
  )
}

beforeEach(() => {
  installFetchMock()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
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

  it('lets the student read a lesson and pass the theory quiz in the UI', async () => {
    const user = userEvent.setup()
    render(<App />)

    expect(await screen.findByText('Материалы модуля')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /Терминал и файлы/ }))
    expect(await screen.findByText(/Основной материал W01/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /Проверка теории W01/ }))
    expect(await screen.findByText(/Что попадает в commit/)).toBeInTheDocument()

    await user.click(screen.getByLabelText('Снимок index'))
    await user.click(screen.getByLabelText('Состояние working tree и index'))
    await user.click(screen.getByRole('button', { name: 'Проверить теорию' }))

    expect(await screen.findByText('Результат: 2 из 2')).toBeInTheDocument()
    expect(screen.getByText('Тест пройден')).toBeInTheDocument()
  })
})
