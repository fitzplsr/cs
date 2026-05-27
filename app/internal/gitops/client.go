package gitops

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Client struct {
	Root string
}

func BranchName(prefix string, taskID string, title string) string {
	slug := strings.ToLower(title)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = strings.Trim(re.ReplaceAllString(slug, "-"), "-")
	return prefix + taskID + "-" + slug
}

func ManualPRCommands(branch string, base string, title string) string {
	return fmt.Sprintf("git push -u origin %s\ngh pr create --base %s --head %s --title %s\n", branch, base, branch, title)
}

func (c Client) RunGit(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.Root
	return cmd.CombinedOutput()
}

func (c Client) HasGH() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func (c Client) RunGH(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	cmd.Dir = c.Root
	return cmd.CombinedOutput()
}
