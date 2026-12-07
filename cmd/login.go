package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/gianpaj/sexyvoice-cli/internal/api"
	"github.com/gianpaj/sexyvoice-cli/internal/auth"
	"github.com/gianpaj/sexyvoice-cli/internal/config"
	"github.com/gianpaj/sexyvoice-cli/internal/output/styles"
	"github.com/gianpaj/sexyvoice-cli/internal/output/ui"
)

func isAuthError(err error) bool {
	return strings.Contains(err.Error(), "authentication failed") ||
		strings.Contains(err.Error(), "invalid API key")
}

func NewLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with your SexyVoice API key",
		Long:  "Opens your browser to authenticate with SexyVoice and saves your API key locally",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLogin(cmd.Root().Version)
		},
	}
}

func runLogin(version string) error {
	const example = `sexyvoice tts "Hello from SexyVoice" --voice achernar --model-id ` + api.ModelIDGPro38 + " -o hello.wav"

	if term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Println(ui.PaddedLogo())
	}
	fmt.Println("Opening your browser to authenticate...")
	fmt.Println(styles.Dim("Waiting for authentication... (Ctrl+C to cancel)"))

	apiKey, err := auth.Login(api.GetDashboardURL())
	if err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	fmt.Println(styles.Dim("Verifying API key..."))
	client := api.NewClient(api.ClientOptions{
		APIKey:  apiKey,
		Version: version,
	})
	if err := client.ValidateAPIKey(); err != nil {
		// 401 means the key itself is bad — don't save it
		if isAuthError(err) {
			return fmt.Errorf("API key appears to be invalid: %w", err)
		}
		// Network or other transient error — save the key and warn
		if err := config.SaveAPIKey(apiKey); err != nil {
			return err
		}
		fmt.Println(styles.Error("Could not verify API key: " + err.Error()))
		fmt.Println(styles.Dim("Key saved anyway. To test it, run " + example))
		return nil
	}

	if err := config.SaveAPIKey(apiKey); err != nil {
		return err
	}

	fmt.Println(styles.Success("Logged in successfully!"))
	fmt.Println(styles.Dim("Try " + example))
	return nil
}
