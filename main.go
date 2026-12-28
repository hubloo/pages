// Command pages puts folders of HTML files online from where they are. `pages serve` is its server,
// `pages publish` puts a folder online and prints its address, `pages list` and `pages remove` manage
// what is online, `pages setup` teaches a coding agent to publish, and `pages version` prints its
// version, its commit and the Go that built it.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/hubloo/pages/internal/app"
	"github.com/hubloo/pages/pkg/kit/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	program := cli.Program{
		Name:     "pages",
		Short:    "Put the HTML pages of your coding agents online, from where they are",
		Commands: app.Commands(),
	}
	code := program.Execute(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
