package claudecode_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/claudecode"
)

func TestTheSkillComesAndGoes(t *testing.T) {
	t.Parallel()
	settings := t.TempDir()

	for range 2 {
		file, err := claudecode.Setup(settings)
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(settings, "skills", "pages", "SKILL.md"), file)
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		assert.Regexp(t, `^---\nname: pages\ndescription: .+\n---\n`, string(content))
	}

	for range 2 {
		require.NoError(t, claudecode.Remove(settings))
		assert.NoDirExists(t, filepath.Join(settings, "skills", "pages"))
	}
}

func TestAFolderThatCannotBeWrittenIsTold(t *testing.T) {
	t.Parallel()
	_, err := claudecode.Setup("/dev/null")
	require.Error(t, err)
}
