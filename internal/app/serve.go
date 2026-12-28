package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/site"
	"github.com/hubloo/pages/pkg/kit/cli"
	"github.com/hubloo/pages/pkg/kit/logger"
	"github.com/hubloo/pages/pkg/version"
)

// ErrStopped is a server that stopped without being asked to.
var ErrStopped = errors.New("SERVER_STOPPED")

func serveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Serve the pages until it is stopped",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return &cli.ExitError{Code: cli.ExitRefused, Err: err}
			}
			log, err := logger.New(cmd.ErrOrStderr(), cfg.Log.Level, cfg.Log.Pretty)
			if err != nil {
				return &cli.ExitError{Code: cli.ExitRefused, Err: err}
			}
			return Run(cmd.Context(), cfg, log)
		},
	}
}

// Run serves the pages of a configuration until ctx ends.
func Run(ctx context.Context, cfg config.Config, log zerolog.Logger) error {
	if err := os.MkdirAll(cfg.Dir, 0o750); err != nil {
		return err //nolint:wrapcheck // names the folder
	}
	application := fx.New(
		fx.NopLogger,
		fx.Supply(cfg, log),
		site.Module,
		fx.Provide(func(s *site.Site) http.Handler { return s }),
		fx.Supply(listen((&net.ListenConfig{}).Listen)),
		fx.Invoke(serve),
	)
	if err := application.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("start the server: %w", err)
	}
	var stopped error
	select {
	case <-ctx.Done():
	case <-application.Wait():
		stopped = ErrStopped
	}
	return errors.Join(stopped, application.Stop(context.WithoutCancel(ctx)))
}

// listen opens the listener of an address, as net.ListenConfig does.
type listen func(ctx context.Context, network, address string) (net.Listener, error)

// serve listens on the address of the configuration for the life of the application, and stops the
// application when it cannot any more.
func serve(lc fx.Lifecycle, shutdowner fx.Shutdowner, cfg config.Config, handler http.Handler, log zerolog.Logger, open listen) {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := open(ctx, "tcp", cfg.Address)
			if err != nil {
				return err //nolint:wrapcheck // names the address
			}
			log.Info().Str("version", cli.Describe(version.Current())).Str("address", listener.Addr().String()).
				Str("url", cfg.URL.String()).Str("folder", cfg.Dir).Msg("serving")
			go func() {
				if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
					log.Error().Err(err).Msg("the server stopped")
					_ = shutdowner.Shutdown()
				}
			}()
			return nil
		},
		OnStop: server.Shutdown,
	})
}
