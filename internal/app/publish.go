package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/library"
	kitconfig "github.com/hubloo/pages/pkg/kit/config"
)

var (
	// ErrNoServer is a machine whose server does not answer.
	ErrNoServer = errors.New("NO_SERVER")
	// ErrClosed is a page that is made and does not open.
	ErrClosed = errors.New("PAGE_DOES_NOT_OPEN")
)

func publishCommand() *cobra.Command {
	var keep, replace bool
	command := &cobra.Command{
		Use:   "publish <folder> [name]",
		Short: "Put a folder of HTML files online from where it is, and print its address",
		Long: `Put a folder of HTML files online from where it is, and print its address.

A page is always a folder, even for one file: its index.html opens first, and any file you add to it
is online too, but the hidden ones. Nothing is copied: the page is a link to your folder, so an edit
shows on the next load, and the page goes when the folder does.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			request := library.Request{Keep: keep, Replace: replace}
			if len(args) == 2 {
				request.Name = args[1]
			}
			address, err := publish(cmd, args[0], request)
			if err != nil {
				return refused(err)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), address)
			return err //nolint:wrapcheck // the writer's error, as it is
		},
	}
	command.Flags().BoolVar(&keep, "keep", false, "copy the work, for a page that stays when the original goes")
	command.Flags().BoolVar(&replace, "replace", false, "take a name that opens another page")
	return command
}

// publish puts the work at path online, and returns its address. The name of the request is the one
// asked for, if any.
func publish(cmd *cobra.Command, path string, request library.Request) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err //nolint:wrapcheck // names the variable
	}
	home, err := kitconfig.Home()
	if err != nil {
		return "", err //nolint:wrapcheck // says what is missing
	}
	if request.Work, err = library.Work(path, home); err != nil {
		return "", err //nolint:wrapcheck // names the file
	}
	dir := library.Dir(cfg.Dir)
	if entry, online := dir.Inside(request.Work); online {
		return address(cfg.URL, entry), opens(cmd.Context(), cfg, entry)
	}
	if request.Name, err = library.Name(request.Work, request.Name); err != nil {
		return "", err //nolint:wrapcheck // says what to do
	}
	if err := dir.Publish(request); err != nil {
		return "", err //nolint:wrapcheck // names the page
	}
	if !request.Keep && library.Passing(request.Work, temporary()...) {
		cmd.PrintErrln("the page goes with its folder, a temporary one or a git worktree: --keep makes one that stays")
	}
	return address(cfg.URL, request.Name), opens(cmd.Context(), cfg, request.Name)
}

// temporary lists the folders the system empties, under each of their names.
func temporary() []string {
	folders := []string{"/tmp", kitconfig.TempDir()}
	for _, folder := range folders {
		if real, err := filepath.EvalSymlinks(folder); err == nil {
			folders = append(folders, real)
		}
	}
	return folders
}

// opens checks that a page that is made opens.
func opens(ctx context.Context, cfg config.Config, entry string) error {
	status, err := ask(ctx, cfg, entry)
	if err == nil && status != http.StatusOK {
		return fmt.Errorf("%w: %s answers %d", ErrClosed, address(cfg.URL, entry), status)
	}
	return err
}

// ask returns what the server of this machine answers for an entry.
func ask(ctx context.Context, cfg config.Config, entry string) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead,
		address(&url.URL{Scheme: "http", Host: cfg.Address}, entry), http.NoBody)
	if err != nil {
		return 0, err //nolint:wrapcheck // names the address
	}
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		return 0, fmt.Errorf("%w: pages serve runs it: %w", ErrNoServer, err)
	}
	return response.StatusCode, response.Body.Close() //nolint:wrapcheck // an empty answer
}

// address is where a page opens on a site.
func address(site *url.URL, entry string) string {
	return site.JoinPath((&url.URL{Path: entry}).EscapedPath(), "/").String()
}
