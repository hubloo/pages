// Package app holds the commands of Pages, and assembles its server.
package app

import "github.com/spf13/cobra"

// Commands returns the commands of pages.
func Commands() []*cobra.Command {
	return []*cobra.Command{serveCommand()}
}
