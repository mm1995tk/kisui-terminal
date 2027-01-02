package ctlclient

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed skill/SKILL.md
var skillMD []byte

// SkillDir is where "skill install" writes by default, for the home directory home.
func SkillDir(home string) string { return filepath.Join(home, ".claude", "skills", "shijimi") }

// InstallSkill writes SKILL.md into dir and returns the file path.
func InstallSkill(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, skillMD, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
