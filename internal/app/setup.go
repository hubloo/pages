package app

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hubloo/pages/internal/claudecode"
	"github.com/hubloo/pages/internal/config"
)

func setupCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "setup",
		Short: "Teach a coding agent to publish pages",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	var remove bool
	claude := &cobra.Command{
		Use:   "claude-code",
		Short: "Give Claude Code a skill that tells it when to publish a page, and how",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			settings, err := config.ClaudeCode()
			if err != nil {
				return err //nolint:wrapcheck // says what is missing
			}
			if remove {
				return claudecode.Remove(settings) //nolint:wrapcheck // names the file
			}
			file, err := claudecode.Setup(settings)
			if err != nil {
				return err //nolint:wrapcheck // names the file
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), file)
			return err //nolint:wrapcheck // the writer's error, as it is
		},
	}
	claude.Flags().BoolVar(&remove, "remove", false, "take the skill away")
	command.AddCommand(claude)
	return command
}
