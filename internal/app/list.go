package app

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/library"
)

func listCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the pages of this machine, and where their work is",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err //nolint:wrapcheck // names the variable
			}
			entries, err := library.Dir(cfg.Dir).Entries()
			if err != nil {
				return err //nolint:wrapcheck // names the folder
			}
			table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, entry := range entries {
				line := address(cfg.URL, entry.Name) + "\t" + entry.Work
				switch {
				case entry.Gone:
					line += " (gone: the page does not open)"
				case entry.Copy:
					line += " (a copy)"
				}
				_, _ = fmt.Fprintln(table, line)
			}
			return table.Flush() //nolint:wrapcheck // the writer's error, as it is
		},
	}
}
