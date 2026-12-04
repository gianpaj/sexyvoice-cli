package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gianpaj/sexyvoice-cli/internal/config"
)

func TestTTSCmd_Stdout(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	audio := []byte("RIFF....WAVE")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/speech":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode failed: %v", err)
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			if body["model"] != "gpro38" || body["voice"] != "achernar" || body["input"] != "hello" ||
				body["style"] != "happy" || body["seed"] != float64(0) {
				t.Errorf("unexpected speech request: %v", body)
			}
			if _, ok := body["response_format"]; ok {
				t.Errorf("expected the API to choose the default audio format: %v", body)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"url": "http://" + r.Host + "/audio.wav"})
		case "/audio.wav":
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(audio)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	t.Setenv("SEXYVOICE_API_URL", server.URL+"/api/v1/speech")
	if err := config.SaveAPIKey("test-key"); err != nil {
		t.Fatalf("SaveAPIKey failed: %v", err)
	}

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	cmd := NewTTSCmd()
	cmd.SetArgs([]string{"hello", "--voice", "achernar", "--model-id", "gpro38", "--style", "happy", "--seed", "0", "-o", "-"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	_ = w.Close()

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	if !bytes.Equal(buf.Bytes(), audio) {
		t.Fatalf("unexpected stdout audio: %q", buf.Bytes())
	}
}

func TestTTSCmd_RequiresVoiceAndModel(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"hello", "-o", "-"}, "--voice is required"},
		{[]string{"hello", "-o", "-", "--voice", "achernar"}, "--model-id is required"},
	} {
		cmd := NewTTSCmd()
		cmd.SetArgs(tt.args)
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("Execute(%v) = %v, want %q", tt.args, err, tt.want)
		}
	}
}
