package app_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/pkg/kit/cli"
)

func TestListTellsWhereTheWorkIs(t *testing.T) {
	home := online(t)
	gone, copied := page(t, home, "gone"), page(t, home, "copied")
	for _, args := range [][]string{{"publish", gone}, {"publish", "--keep", copied}} {
		code, _, errOut := pages(t, args...)
		require.Zero(t, code, errOut)
	}
	require.NoError(t, os.RemoveAll(gone))

	code, out, _ := pages(t, "list")

	assert.Zero(t, code)
	assert.Regexp(t, `/copied/ +\S+/\.kept/copied \(a copy\)\n`, out)
	assert.Regexp(t, `/gone/ +`+gone+` \(gone: the page does not open\)\n`, out)

	t.Setenv("PAGES_DIR", write(t, "", home, "file"))
	code, _, _ = pages(t, "list")
	assert.Equal(t, cli.ExitFailed, code)
}
