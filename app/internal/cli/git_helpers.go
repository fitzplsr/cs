package cli

import "os/exec"

func gitCombined(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	return cmd.CombinedOutput()
}

func ghCombined(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	cmd.Dir = root
	return cmd.CombinedOutput()
}
