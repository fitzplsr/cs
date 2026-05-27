package course

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type LearningLines struct {
	Lines []LearningLine `yaml:"lines" json:"lines"`
}

type LearningLine struct {
	ID    string             `yaml:"id" json:"id"`
	Title string             `yaml:"title" json:"title"`
	Nodes []LearningLineNode `yaml:"nodes" json:"nodes"`
}

type LearningLineNode struct {
	ID       string   `yaml:"id" json:"id"`
	Title    string   `yaml:"title" json:"title"`
	ModuleID string   `yaml:"module_id" json:"module_id"`
	TaskIDs  []string `yaml:"task_ids" json:"task_ids"`
}

type RelatedLearningLine struct {
	Line     LearningLine       `json:"line"`
	Previous []LearningLineNode `json:"previous"`
	Current  LearningLineNode   `json:"current"`
	Future   []LearningLineNode `json:"future"`
}

func LoadLearningLines(root string) (*LearningLines, error) {
	data, err := os.ReadFile(filepath.Join(root, "course", "learning-lines.yml"))
	if err != nil {
		if os.IsNotExist(err) {
			return &LearningLines{}, nil
		}
		return nil, err
	}
	var lines LearningLines
	if err := yaml.Unmarshal(data, &lines); err != nil {
		return nil, err
	}
	return &lines, nil
}

func (l *LearningLines) RelatedToTask(taskID string) *RelatedLearningLine {
	if l == nil {
		return nil
	}
	for _, line := range l.Lines {
		for index, node := range line.Nodes {
			if containsString(node.TaskIDs, taskID) {
				return &RelatedLearningLine{
					Line:     line,
					Previous: append([]LearningLineNode(nil), line.Nodes[:index]...),
					Current:  node,
					Future:   append([]LearningLineNode(nil), line.Nodes[index+1:]...),
				}
			}
		}
	}
	return nil
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
