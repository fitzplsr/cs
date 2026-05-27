package cli

import (
	"fmt"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/vault"
	"github.com/spf13/cobra"
)

func newNoteCommand(cfg *app.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "note", Short: "Work with Obsidian notes"}
	newCmd := &cobra.Command{Use: "new", Short: "Create a note"}
	newCmd.AddCommand(newConceptNoteCommand(cfg))
	cmd.AddCommand(newCmd)
	return cmd
}

func newConceptNoteCommand(cfg *app.Config) *cobra.Command {
	var topic string
	cmd := &cobra.Command{
		Use:   "concept TITLE",
		Short: "Create a concept note",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := vault.CreateConceptNote(cfg.Root, args[0], topic)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created note %s\n", path)
			return nil
		},
	}
	cmd.Flags().StringVar(&topic, "topic", "general", "knowledge base topic")
	return cmd
}
