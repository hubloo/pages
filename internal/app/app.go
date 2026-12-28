// Package app holds the commands of Pages, and assembles its server.
package app

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/hubloo/pages/internal/library"
	"github.com/hubloo/pages/pkg/kit/cli"
)

// Commands returns the commands of pages.
func Commands() []*cobra.Command {
	return []*cobra.Command{serveCommand(), publishCommand(), listCommand(), removeCommand(), setupCommand()}
}

// refusals are the errors that tell the user to ask for something else.
var refusals = []error{
	library.ErrTaken, library.ErrNotLink, library.ErrNoPage, library.ErrNotFolder, library.ErrNotPage, library.ErrTooWide, library.ErrNoName,
}

// refused gives an error the exit code of a refusal when it is one.
func refused(err error) error {
	for _, refusal := range refusals {
		if errors.Is(err, refusal) {
			return &cli.ExitError{Code: cli.ExitRefused, Err: err}
		}
	}
	return err
}
