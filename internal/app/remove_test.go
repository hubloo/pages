package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/pkg/kit/cli"
)

func TestRemoveTakesAPageOffline(t *testing.T) {
	report := page(t, online(t), "report")
	code, address, _ := pages(t, "publish", report)
	require.Zero(t, code)

	code, _, errOut := pages(t, "remove", address[:len(address)-1])
	assert.Zero(t, code, errOut)
	assert.DirExists(t, report)

	code, _, errOut = pages(t, "remove", "report")
	assert.Equal(t, cli.ExitRefused, code)
	assert.Contains(t, errOut, "NO_SUCH_PAGE")
}
