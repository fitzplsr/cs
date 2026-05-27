import { BookOpen, CheckCircle2, ListChecks } from 'lucide-react'
import { useState } from 'react'
import { loadLesson, loadQuiz, submitQuiz } from '../api'
import type { LessonContent, ModuleView, QuizResult, QuizView } from '../types'

export function LearningMaterials({ module }: { module: ModuleView }) {
  const lessons = module.lessons ?? []
  const quizzes = module.quizzes ?? []
  const [lesson, setLesson] = useState<LessonContent | null>(null)
  const [quiz, setQuiz] = useState<QuizView | null>(null)
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [result, setResult] = useState<QuizResult | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function openLesson(lessonID: string) {
    setBusy(true)
    setError('')
    try {
      setLesson(await loadLesson(lessonID))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось загрузить урок')
    } finally {
      setBusy(false)
    }
  }

  async function openQuiz(quizID: string) {
    setBusy(true)
    setError('')
    setResult(null)
    setAnswers({})
    try {
      setQuiz(await loadQuiz(quizID))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось загрузить тест')
    } finally {
      setBusy(false)
    }
  }

  async function checkQuiz() {
    if (!quiz) {
      return
    }
    setBusy(true)
    setError('')
    try {
      setResult(await submitQuiz(quiz.id, answers))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось проверить теорию')
    } finally {
      setBusy(false)
    }
  }

  if (lessons.length === 0 && quizzes.length === 0) {
    return null
  }

  return (
    <section className="learning-materials">
      <div className="material-header">
        <p className="eyebrow">Теория и проверка</p>
        <h3>Материалы модуля</h3>
      </div>
      <div className="material-grid">
        <div>
          <h4>Уроки</h4>
          <div className="material-list">
            {lessons.map((item) => (
              <button disabled={busy} key={item.id} onClick={() => openLesson(item.id)} type="button">
                <BookOpen aria-hidden="true" size={16} />
                <span>
                  <strong>{item.title}</strong>
                  <em>{item.estimated_minutes} мин</em>
                </span>
              </button>
            ))}
          </div>
        </div>
        <div>
          <h4>Тесты</h4>
          <div className="material-list">
            {quizzes.map((item) => (
              <button disabled={busy} key={item.id} onClick={() => openQuiz(item.id)} type="button">
                <ListChecks aria-hidden="true" size={16} />
                <span>
                  <strong>{item.title}</strong>
                  <em>зачет от {item.passing_score}</em>
                </span>
              </button>
            ))}
          </div>
        </div>
      </div>
      {error && <p className="action-error">{error}</p>}
      {lesson && (
        <article className="lesson-reader">
          <h4>{lesson.title}</h4>
          <pre>{lesson.content}</pre>
        </article>
      )}
      {quiz && (
        <form
          className="quiz-panel"
          onSubmit={(event) => {
            event.preventDefault()
            void checkQuiz()
          }}
        >
          <h4>{quiz.title}</h4>
          {quiz.questions.map((question, index) => (
            <fieldset key={question.id}>
              <legend>
                {index + 1}. {question.prompt}
              </legend>
              {question.options.map((option) => (
                <label key={option.id}>
                  <input
                    checked={answers[question.id] === option.id}
                    name={question.id}
                    onChange={() =>
                      setAnswers((current) => ({
                        ...current,
                        [question.id]: option.id
                      }))
                    }
                    type="radio"
                    value={option.id}
                  />
                  {option.text}
                </label>
              ))}
            </fieldset>
          ))}
          <button disabled={busy} type="submit">
            <CheckCircle2 aria-hidden="true" size={16} />
            Проверить теорию
          </button>
        </form>
      )}
      {result && (
        <section className={result.passed ? 'quiz-result quiz-result-ok' : 'quiz-result quiz-result-bad'}>
          <h4>
            Результат: {result.score} из {result.total}
          </h4>
          <p>{result.message}</p>
          <ul>
            {result.answers.map((answer) => (
              <li key={answer.question_id}>
                <strong>{answer.correct ? 'Верно' : 'Нужно повторить'}</strong>
                {answer.explanation && <span>{answer.explanation}</span>}
              </li>
            ))}
          </ul>
        </section>
      )}
    </section>
  )
}
