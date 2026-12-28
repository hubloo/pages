package app

import (
	"github.com/spf13/cobra"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/library"
)

func removeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name or address>",
		Short: "Take a page offline, and leave its work as it is",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err //nolint:wrapcheck // names the variable
			}
			return refused(library.Dir(cfg.Dir).Remove(args[0]))
		},
	}
}
