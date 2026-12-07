package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallAgentSkill(t *testing.T) {
	home := t.TempDir()
	for _, agent := range NewSetupCmd().ValidArgs {
		t.Run(agent, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				if err := installAgentSkill(home, agentSkillDirs[agent]); err != nil {
					t.Fatal(err)
				}
			}
			dir := filepath.Join(home, ".agents", "skills", skillName)
			content, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(content, skillContent) {
				t.Fatal("installed skill differs from the bundled skill")
			}
			if parts := agentSkillDirs[agent]; parts != nil {
				link := filepath.Join(append([]string{home}, parts...)...)
				target, err := os.Readlink(filepath.Join(link, skillName))
				if err != nil {
					t.Fatal(err)
				}
				if target != dir {
					t.Fatalf("skill link points to %q, want %q", target, dir)
				}
			}
		})
	}
}
