package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newInitCommand(cfg *app.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize local course progress state",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := filepath.Abs(cfg.Root)
			if err != nil {
				return err
			}
			if _, err := exec.LookPath("git"); err != nil {
				return fmt.Errorf("git is required: %w", err)
			}
			if out, err := gitOutput(root, "rev-parse", "--is-inside-work-tree"); err != nil || string(out) != "true\n" {
				return fmt.Errorf("%s is not a git repository", root)
			}
			manifest, err := course.Load(root)
			if err != nil {
				return err
			}
			state, _, err := progress.LoadOrInit(root, manifest, cfg.Now())
			if err != nil {
				return err
			}
			if err := vault.CreateBaseVault(root, manifest, state); err != nil {
				return err
			}
			printDependencyWarnings(cmd, dependencyWarningNames(runningInDockerRuntime()))
			fmt.Fprintln(cmd.OutOrStdout(), "Initialized cs-progress-tracker")
			return nil
		},
	}
}

func gitOutput(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	return cmd.Output()
}

func printDependencyWarnings(cmd *cobra.Command, names []string) {
	for _, name := range names {
		if _, err := exec.LookPath(name); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: dependency %s not found\n", name)
		}
	}
	if _, err := exec.LookPath("docker"); err == nil {
		check := exec.Command("docker", "compose", "version")
		if err := check.Run(); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "warning: dependency docker compose not available")
		}
	}
}

func dependencyWarningNames(inDockerRuntime bool) []string {
	names := []string{"g++", "go", "python3", "node", "npm"}
	if inDockerRuntime {
		return names
	}
	return append(names, "docker", "gh")
}

func runningInDockerRuntime() bool {
	if os.Getenv("CS_TRACKER_DOCKER") == "1" {
		return true
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	return false
}
