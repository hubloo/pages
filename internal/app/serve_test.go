package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/pkg/kit/cli"
)

// freeAddress returns an address nothing listens on.
func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

func configuration(t *testing.T, address string) config.Config {
	t.Helper()
	return config.Config{Dir: filepath.Join(t.TempDir(), "Pages"), Address: address, URL: &url.URL{Scheme: "http", Host: address}, Title: "Your pages"}
}

// started tells when the server logs its first line.
type started chan struct{}

func (s started) Write(line []byte) (int, error) {
	select {
	case s <- struct{}{}:
	default:
	}
	return len(line), nil
}

// shutdowner tells when the application is asked to stop.
type shutdowner chan struct{}

func (s shutdowner) Shutdown(...fx.ShutdownOption) error {
	s <- struct{}{}
	return nil
}

func TestTheServerRunsUntilItIsStopped(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithCancel(t.Context())
	cfg := configuration(t, freeAddress(t))
	ready, ended := make(started, 1), make(chan error, 1)
	go func() { ended <- Run(ctx, cfg, zerolog.New(ready)) }()
	<-ready

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, cfg.URL.String(), http.NoBody)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	content, err := io.ReadAll(response.Body)
	require.NoError(t, errors.Join(err, response.Body.Close()))
	assert.Contains(t, string(content), "Your pages")
	assert.DirExists(t, cfg.Dir)

	stop()
	require.NoError(t, <-ended)
}

func TestAServerThatCannotStartSaysWhy(t *testing.T) {
	t.Parallel()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	taken := configuration(t, listener.Addr().String())
	require.ErrorContains(t, Run(t.Context(), taken, zerolog.Nop()), "address already in use")

	taken.Dir = "/dev/null/Pages"
	require.Error(t, Run(t.Context(), taken, zerolog.Nop()))
}

func TestAServerThatDiesStopsTheProgram(t *testing.T) {
	t.Parallel()
	lifecycle, stops := fxtest.NewLifecycle(t), make(shutdowner, 1)
	closed := func(ctx context.Context, network, address string) (net.Listener, error) {
		listener, err := (&net.ListenConfig{}).Listen(ctx, network, address)
		require.NoError(t, err)
		return listener, listener.Close()
	}
	serve(lifecycle, stops, configuration(t, "127.0.0.1:0"), http.NotFoundHandler(), zerolog.Nop(), closed)
	lifecycle.RequireStart()
	<-stops
	lifecycle.RequireStop()
}

func TestServeRefusesAnUnknownLogLevel(t *testing.T) {
	t.Setenv("PAGES_DIR", t.TempDir())
	t.Setenv("PAGES_LOG_LEVEL", "loud")
	command := serveCommand()
	command.SetArgs(nil)
	command.SilenceErrors, command.SilenceUsage = true, true

	assert.Equal(t, cli.ExitRefused, cli.Code(command.ExecuteContext(t.Context())))
}
