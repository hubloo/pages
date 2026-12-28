// Package claudecode plugs Pages into Claude Code, through a skill among the ones of the user.
package claudecode

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed skill.md
var skill []byte

// Setup writes the skill into the folder of the settings of Claude Code, over an earlier one, and
// returns its file.
func Setup(settings string) (string, error) {
	folder := folder(settings)
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return "", err //nolint:wrapcheck // names the folder
	}
	file := filepath.Join(folder, "SKILL.md")
	return file, os.WriteFile(file, skill, 0o600) //nolint:wrapcheck // names the file
}

// Remove takes the skill away; a skill that is not there is not an error.
func Remove(settings string) error {
	return os.RemoveAll(folder(settings)) //nolint:wrapcheck // names the folder
}

func folder(settings string) string { return filepath.Join(settings, "skills", "pages") }
