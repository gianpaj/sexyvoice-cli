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
		name   string
		format string
	}{
		{name: "default"},
		{name: "explicit WAV", format: "wav"},
		{name: "WAV MIME type", format: "audio/wav"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			cmd := NewCurlCmd()
			cmd.SetOut(&output)
			args := []string{}
			if tt.format != "" {
				args = []string{"Hello from SexyVoice", "--voice", "achernar", "--model-id", "gpro38", "--format", tt.format}
			}
			cmd.SetArgs(args)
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
			if tt.format == "" && strings.Contains(output.String(), `"response_format"`) {
				t.Errorf("unexpected response format in curl command:\n%s", &output)
			}
			if tt.format != "" && !strings.Contains(output.String(), `"response_format": "wav"`) {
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

	request := api.TTSRequest{
		Input:          "hello",
		Voice:          "achernar",
		Model:          api.ModelIDGPro38,
		ResponseFormat: "wav",
		Style:          &style,
		Seed:           &seed,
	}
	cmd, err := generateCurlCommand(request, curlOptions{
		Oneline: true,
		APIURL:  "https://sexyvoice.ai/api/v1/speech",
	})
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
