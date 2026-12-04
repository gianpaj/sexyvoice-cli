package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gianpaj/sexyvoice-cli/internal/api"
)

func TestCurlCmd_GeminiExample(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	for _, tt := range []struct {
		name string
		args []string
	}{
		{name: "default", args: []string{}},
		{name: "explicit WAV", args: []string{"Hello from SexyVoice", "--voice", "achernar", "--model-id", "gpro38", "--format", "wav"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			cmd := NewCurlCmd()
			cmd.SetOut(&output)
			cmd.SetArgs(tt.args)
			if err := cmd.Execute(); err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			for _, fragment := range []string{
				`"input": "Hello from SexyVoice"`,
				`"voice": "achernar"`,
				`"model": "gpro38"`,
				"$(sexyvoice key)",
			} {
				if !strings.Contains(output.String(), fragment) {
					t.Errorf("expected curl command to contain %q\n%s", fragment, &output)
				}
			}
			if strings.Contains(output.String(), `"response_format": "wav"`) != (len(tt.args) > 0) {
				t.Errorf("unexpected response format in curl command:\n%s", &output)
			}
			if strings.Contains(output.String(), "--output") {
				t.Errorf("expected JSON on stdout:\n%s", &output)
			}
		})
	}
}

func TestGenerateCurlCommand_WithStyleAndSeed(t *testing.T) {
	style := "happy"
	seed := 42

	cmd, err := generateCurlCommand(CurlOptions{
		Text:    "hello",
		Voice:   "achernar",
		ModelID: api.ModelIDGPro38,
		Format:  "wav",
		Oneline: true,
		APIURL:  "https://sexyvoice.ai/api/v1/speech",
	}, &api.TTSOptions{Style: &style, Seed: &seed})
	if err != nil {
		t.Fatalf("generateCurlCommand failed: %v", err)
	}

	for _, fragment := range []string{`"style":"happy"`, `"seed":42`, `"response_format":"wav"`} {
		if !strings.Contains(cmd, fragment) {
			t.Fatalf("expected curl command to contain %q\n%s", fragment, cmd)
		}
	}
}

func TestCurlCmd_RequiresVoiceAndModelForText(t *testing.T) {
	cmd := NewCurlCmd()
	cmd.SetArgs([]string{"hello"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected validation error")
	}
}
