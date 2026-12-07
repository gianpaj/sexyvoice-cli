package cmd

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gianpaj/sexyvoice-cli/internal/config"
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
				link = filepath.Join(link, skillName)
				if _, err := os.Readlink(link); err != nil {
					t.Fatal(err)
				}
				target, err := os.Stat(link)
				if err != nil {
					t.Fatal(err)
				}
				shared, err := os.Stat(dir)
				if err != nil {
					t.Fatal(err)
				}
				if !os.SameFile(target, shared) {
					t.Fatalf("skill link at %q must resolve to %q", link, dir)
				}
			}
		})
	}
}

func TestInstallAgentSkillPreservesExistingDirectory(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".claude", "skills", skillName)
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(path, "SKILL.md")
	original := []byte("Custom skill")
	if err := os.WriteFile(skill, original, 0600); err != nil {
		t.Fatal(err)
	}

	err := installAgentSkill(home, agentSkillDirs["claude-code"])
	if err == nil || !strings.Contains(err.Error(), "move the existing skill at "+fmt.Sprintf("%q", path)) {
		t.Fatalf("installAgentSkill returned %v, want recovery instructions for %s", err, path)
	}
	content, err := os.ReadFile(skill)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, original) {
		t.Fatal("setup overwrote the custom skill")
	}
}

func TestSetupCredentials(t *testing.T) {
	configFile := ConfigFile
	t.Cleanup(func() { ConfigFile = configFile })

	for _, test := range []struct {
		name      string
		key       string
		useConfig bool
		status    int
		wantError string
	}{
		{
			name:   "valid environment key",
			key:    "fixture-key",
			status: http.StatusOK,
		},
		{
			name:      "invalid environment key",
			key:       "fixture-key",
			status:    http.StatusUnauthorized,
			wantError: "replace SEXYVOICE_API_KEY",
		},
		{
			name:      "valid selected config",
			key:       "fixture-key",
			useConfig: true,
			status:    http.StatusOK,
		},
		{
			name:      "selected config without a key",
			useConfig: true,
			wantError: "no API key found in the selected config",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv(config.EnvAuthHeaderPrefix, "")
			t.Setenv(config.EnvAPIKey, "")

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if test.status == 0 {
					t.Error("setup contacted the API without credentials")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/voices" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer "+test.key {
					t.Errorf("unexpected Authorization header: %q", got)
				}
				w.WriteHeader(test.status)
				fmt.Fprint(w, `{"data":[]}`)
			}))
			defer server.Close()
			t.Setenv(config.EnvAPIURL, server.URL+"/api/v1/speech")

			args := []string{"setup", "codex"}
			if test.useConfig {
				configFile := filepath.Join(home, "test.toml")
				if err := os.WriteFile(configFile, []byte(fmt.Sprintf("api_key = %q\n", test.key)), 0600); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--config", configFile)
			} else {
				t.Setenv(config.EnvAPIKey, test.key)
			}

			var output bytes.Buffer
			root := NewRootCmd("test")
			root.SetOut(&output)
			root.SetErr(&output)
			root.SetArgs(args)

			err := root.Execute()
			ready := strings.Contains(output.String(), "SexyVoice is ready.")
			if test.wantError == "" {
				if err != nil || !ready {
					t.Fatalf("setup returned %v, output: %s", err, &output)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) || ready {
				t.Fatalf("setup returned %v, want error %q and no success message. Output: %s", err, test.wantError, &output)
			}
		})
	}
}

func TestSetupWithoutKeyInNonInteractiveShell(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(config.EnvAPIKey, "")
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()

	var output bytes.Buffer
	root := NewRootCmd("test")
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs([]string{"setup", "codex"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "run sexyvoice login in your terminal") {
		t.Fatalf("setup returned %v, want sign-in instructions", err)
	}
}
