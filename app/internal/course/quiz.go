package course

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Quiz struct {
	ID           string         `yaml:"id" json:"id"`
	ModuleID     string         `yaml:"module_id" json:"module_id"`
	Title        string         `yaml:"title" json:"title"`
	PassingScore int            `yaml:"passing_score" json:"passing_score"`
	Questions    []QuizQuestion `yaml:"questions" json:"questions"`
}

type QuizQuestion struct {
	ID          string       `yaml:"id" json:"id"`
	Prompt      string       `yaml:"prompt" json:"prompt"`
	Type        string       `yaml:"type" json:"type"`
	Options     []QuizOption `yaml:"options" json:"options"`
	Answer      string       `yaml:"answer" json:"answer,omitempty"`
	Explanation string       `yaml:"explanation" json:"explanation,omitempty"`
}

type QuizOption struct {
	ID   string `yaml:"id" json:"id"`
	Text string `yaml:"text" json:"text"`
}

type PublicQuizView struct {
	ID           string               `json:"id"`
	ModuleID     string               `json:"module_id"`
	Title        string               `json:"title"`
	PassingScore int                  `json:"passing_score"`
	Questions    []PublicQuizQuestion `json:"questions"`
}

type PublicQuizQuestion struct {
	ID      string       `json:"id"`
	Prompt  string       `json:"prompt"`
	Type    string       `json:"type"`
	Options []QuizOption `json:"options"`
}

type QuizSubmission struct {
	Answers map[string]string `json:"answers"`
}

type QuizResult struct {
	QuizID      string             `json:"quiz_id"`
	Score       int                `json:"score"`
	Total       int                `json:"total"`
	Passed      bool               `json:"passed"`
	Message     string             `json:"message"`
	SubmittedAt string             `json:"submitted_at,omitempty"`
	Answers     []QuizAnswerResult `json:"answers"`
}

type QuizAnswerResult struct {
	QuestionID  string `json:"question_id"`
	Selected    string `json:"selected,omitempty"`
	Correct     bool   `json:"correct"`
	Expected    string `json:"expected,omitempty"`
	Explanation string `json:"explanation,omitempty"`
}

func (m *Manifest) QuizRefByID(id string) (QuizRef, Module, bool) {
	for _, module := range m.Modules {
		for _, quiz := range module.Quizzes {
			if quiz.ID == id {
				return quiz, module, true
			}
		}
	}
	return QuizRef{}, Module{}, false
}

func LoadQuiz(root string, ref QuizRef) (Quiz, error) {
	path, err := courseFilePath(root, ref.Path)
	if err != nil {
		return Quiz{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Quiz{}, fmt.Errorf("read quiz %s: %w", ref.ID, err)
	}
	var quiz Quiz
	if err := yaml.Unmarshal(data, &quiz); err != nil {
		return Quiz{}, fmt.Errorf("parse quiz %s: %w", ref.ID, err)
	}
	if quiz.ID == "" {
		quiz.ID = ref.ID
	}
	if quiz.Title == "" {
		quiz.Title = ref.Title
	}
	if quiz.PassingScore == 0 {
		quiz.PassingScore = ref.PassingScore
	}
	if quiz.ID == "" {
		return Quiz{}, fmt.Errorf("quiz %s has empty id", ref.Path)
	}
	if len(quiz.Questions) == 0 {
		return Quiz{}, fmt.Errorf("quiz %s has no questions", quiz.ID)
	}
	return quiz, nil
}

func PublicQuiz(quiz Quiz) PublicQuizView {
	view := PublicQuizView{
		ID:           quiz.ID,
		ModuleID:     quiz.ModuleID,
		Title:        quiz.Title,
		PassingScore: quiz.PassingScore,
		Questions:    make([]PublicQuizQuestion, 0, len(quiz.Questions)),
	}
	for _, question := range quiz.Questions {
		view.Questions = append(view.Questions, PublicQuizQuestion{
			ID:      question.ID,
			Prompt:  question.Prompt,
			Type:    question.Type,
			Options: append([]QuizOption(nil), question.Options...),
		})
	}
	return view
}

func EvaluateQuiz(quiz Quiz, submission QuizSubmission) QuizResult {
	result := QuizResult{
		QuizID:  quiz.ID,
		Total:   len(quiz.Questions),
		Answers: make([]QuizAnswerResult, 0, len(quiz.Questions)),
	}
	for _, question := range quiz.Questions {
		selected := submission.Answers[question.ID]
		correct := selected == question.Answer
		if correct {
			result.Score++
		}
		result.Answers = append(result.Answers, QuizAnswerResult{
			QuestionID:  question.ID,
			Selected:    selected,
			Correct:     correct,
			Expected:    question.Answer,
			Explanation: question.Explanation,
		})
	}
	result.Passed = result.Score >= quiz.PassingScore
	if result.Passed {
		result.Message = "Тест пройден"
	} else {
		result.Message = "Тест не пройден"
	}
	return result
}

func SaveQuizResult(root string, result QuizResult) (string, error) {
	if result.SubmittedAt == "" {
		result.SubmittedAt = time.Now().Format(time.RFC3339)
	}
	dir := filepath.Join(root, "progress", "quizzes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create quiz progress dir: %w", err)
	}
	path := filepath.Join(dir, result.QuizID+".json")
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal quiz result: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return "", fmt.Errorf("write quiz result: %w", err)
	}
	return path, nil
}
