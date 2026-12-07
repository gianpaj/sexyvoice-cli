package cmd

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/gianpaj/sexyvoice-cli/internal/api"
	"github.com/gianpaj/sexyvoice-cli/internal/config"
)

const skillName = "sexyvoice-tts"

//go:embed skills/sexyvoice-tts/SKILL.md
var skillContent []byte

var agentSkillDirs = map[string][]string{
	"claude-code": {".claude", "skills"},
	"codex":       nil,
	"cursor":      {".cursor", "skills"},
	"opencode":    nil, // OpenCode also reads ~/.agents/skills.
}

func NewSetupCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "setup AGENT",
		Short:     "Install the SexyVoice skill and sign in",
		ValidArgs: []string{"claude-code", "codex", "cursor", "opencode"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			if err := installAgentSkill(home, agentSkillDirs[args[0]]); err != nil {
				return fmt.Errorf("install skill: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Installed SexyVoice skill for "+args[0]+".")

			customConfig := ConfigFile != "" || (ConfigEnv != "" && ConfigEnv != "default")
			resolve := config.ResolveOptions{EnvName: ConfigEnv, ConfigFile: ConfigFile}
			resolved, err := config.ResolveConfigWithOptions(resolve)
			if err != nil {
				return err
			}
			if resolved.APIKey == "" {
				if customConfig {
					return fmt.Errorf("no API key found in the selected config. Add a key there or set SEXYVOICE_API_KEY")
				}
				if !term.IsTerminal(int(os.Stdout.Fd())) {
					return fmt.Errorf("no API key found. Set SEXYVOICE_API_KEY or run sexyvoice login in your terminal")
				}
				if err := runLogin(cmd.Root().Version); err != nil {
					return err
				}
				resolved, err = config.ResolveConfigWithOptions(resolve)
				if err != nil {
					return err
				}
			}

			client := api.NewClient(api.ClientOptions{
				APIKey:           resolved.APIKey,
				APIURL:           resolved.APIURL,
				AuthHeaderPrefix: resolved.AuthHeaderPrefix,
				Version:          cmd.Root().Version,
			})
			if _, err := client.ListVoices(); err != nil {
				if isAuthError(err) {
					switch {
					case resolved.APIKeySource == "environment":
						return fmt.Errorf("replace SEXYVOICE_API_KEY and rerun setup: %w", err)
					case customConfig:
						return fmt.Errorf("update the API key in the selected config and rerun setup: %w", err)
					default:
						return fmt.Errorf("run 'sexyvoice login' in your terminal and rerun setup: %w", err)
					}
				}
				return fmt.Errorf("could not list voices: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "SexyVoice is ready. Start a new agent session and ask it to save a short voiceover.")
			return nil
		},
	}
}

func installAgentSkill(home string, agentSkillDir []string) error {
	dir := filepath.Join(home, ".agents", "skills", skillName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".skill-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(skillContent)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), filepath.Join(dir, "SKILL.md")); err != nil {
		return err
	}
	if agentSkillDir == nil {
		return nil
	}
	parent := filepath.Join(append([]string{home}, agentSkillDir...)...)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	link := filepath.Join(parent, skillName)
	linkErr := linkAgentSkill(dir, link)
	if linkErr == nil {
		return nil
	}
	if _, err := os.Readlink(link); err == nil {
		// Windows junctions can expand a short path such as RUNNER~1.
		target, targetErr := os.Stat(link)
		shared, sharedErr := os.Stat(dir)
		if targetErr == nil && sharedErr == nil && os.SameFile(target, shared) {
			return nil
		}
	}
	if _, err := os.Lstat(link); err == nil {
		return fmt.Errorf("move the existing skill at %q and rerun setup", link)
	}
	return linkErr
}

func linkAgentSkill(dir, link string) error {
	if runtime.GOOS != "windows" {
		return os.Symlink(dir, link)
	}
	if _, err := os.Lstat(link); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Directory junctions work without Developer Mode or administrator rights.
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	command := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-Command",
		"New-Item -ItemType Junction -Path $env:SEXYVOICE_SKILL_LINK -Value $env:SEXYVOICE_SKILL_TARGET -ErrorAction Stop | Out-Null")
	command.Env = append(os.Environ(), "SEXYVOICE_SKILL_LINK="+link, "SEXYVOICE_SKILL_TARGET="+dir)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("create skill junction at %q: %w\n%s", link, err, output)
	}
	return nil
}
