# SexyVoice CLI

Command-line interface for the [SexyVoice](https://sexyvoice.ai) `/api/v1/speech` API.

It handles:
- browser-based login that rotates or creates an API key through the SexyVoice dashboard
- listing available voices from `GET /api/v1/voices`
- speech generation from `POST /api/v1/speech`
- curl generation for debugging and integrations
- local audio playback and file saving

## Install

### From Source

```bash
go install github.com/gianpaj/sexyvoice-cli@latest
```

Requires Go 1.26 or newer.

### Shell Script

```bash
curl -fsSL https://raw.githubusercontent.com/gianpaj/sexyvoice-cli/main/install.sh | sh
```

To install a specific version:

```bash
curl -fsSL https://raw.githubusercontent.com/gianpaj/sexyvoice-cli/main/install.sh | sh -s v0.1.0
```

### Homebrew

If you publish the formula:

```bash
brew install gianpaj/sexyvoice-cli/sexyvoice-cli
```

## Quick Start

### Add SexyVoice to your agent

Copy the command for your platform and sign in once.

**macOS and Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/gianpaj/sexyvoice-cli/main/install.sh | sh -s -- --agent codex
```

**Windows x64 and ARM64**

```powershell
& ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/gianpaj/sexyvoice-cli/main/install.ps1'))) -Agent codex
```

Omit `-Agent codex` to install only the CLI on Windows.

Use `claude-code`, `codex`, `cursor`, or `opencode` for your agent. If the CLI is
already installed, run `sexyvoice setup codex` instead.

Start a new agent session and ask, "Read `intro.md` aloud and save it as
`intro.wav`." For remote runners and CI, set `SEXYVOICE_API_KEY` in the runner's
secret settings.

### Use the CLI

```bash
# Open the dashboard login flow and save an API key locally
sexyvoice login

# Generate speech and play it immediately
sexyvoice tts "Hello from SexyVoice" --voice achernar --model-id gpro38

# Save to a file instead
sexyvoice tts "Hello from SexyVoice" --voice achernar --model-id gpro38 -o hello.wav

# List available voices
sexyvoice voices

# Generate the equivalent curl command
sexyvoice curl "Hello from SexyVoice" --voice achernar --model-id gpro38 --format wav
```

## Commands

### `sexyvoice setup AGENT`

Installs the bundled skill for your agent, opens browser sign-in if you need
a key, and verifies access by listing voices.

### `sexyvoice login`

Opens the SexyVoice dashboard in your browser and saves an API key locally.
Create a dedicated CLI key or select an existing key to rotate.

### `sexyvoice tts TEXT`

Generate speech audio from text.

Common flags:

| Flag | Short | Description |
|------|-------|-------------|
| `--voice` | `-v` | Voice name to use |
| `--model-id` | `-m` | Model ID from `sexyvoice voices` |
| `--format` | `-f` | Audio format supported by the model |
| `--style` | | Optional style prompt |
| `--seed` | | Optional deterministic seed |
| `--output` | `-o` | Save to file, or use `-` for stdout |
| `--play` | `-p` | Play audio locally |
| `--json` | | Emit CLI result metadata as JSON |

| Model | ID | Audio formats |
|-------|----|---------------|
| Gemini 3.8 Flash TTS | `gpro38` | WAV (default) |
| Grok | `xai` | MP3 (default), WAV |
| Orpheus | `orpheus` | MP3 (default) |

For Grok voices, use `xai` in place of `grok`. Gemini model IDs `gpro` and
`gpro31` are retired. Use `gpro38` with a supported voice such as `achernar`.

### `sexyvoice voices`

List available voices and their model IDs, languages, audio formats, and style
support. Use `--json` for machine-readable output.

### `sexyvoice curl TEXT`

Print a `curl` command for the SexyVoice speech endpoint. Running that command
returns JSON with a `url` field that you can use to download the audio.

### `sexyvoice key`

Print the resolved API key with no trailing newline.

### `sexyvoice config`

Manage config environments in `~/.sexyvoice/sexyvoice.toml`.

### `sexyvoice play FILE`

Play a local WAV or MP3 file.

### `sexyvoice logout`

Remove the saved local API key.

## Configuration

| Item | Location |
|------|----------|
| Config directory | `~/.sexyvoice/` |
| Config file | `~/.sexyvoice/sexyvoice.toml` |
| Env API key override | `SEXYVOICE_API_KEY` |
| Env API URL override | `SEXYVOICE_API_URL` |
| Env auth prefix override | `SEXYVOICE_AUTH_HEADER_PREFIX` |

Default API URL:

```text
https://sexyvoice.ai/api/v1/speech
```

## Notes

- The CLI validates API keys against `GET /api/v1/models`.
- The speech endpoint returns a JSON payload with a file URL; the CLI follows that URL and downloads the audio for playback or saving.
- The current fork intentionally narrows the surface area to the public speech API rather than preserving Rime-specific commands like `hello`, `speedtest`, `usage`, or `upgrade`.
