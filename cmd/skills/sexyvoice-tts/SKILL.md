---
name: sexyvoice-tts
description: Generate speech with the SexyVoice CLI. Use when asked to read text aloud or make a narration, voiceover, WAV, or MP3 with SexyVoice.
---

# SexyVoice speech

Use `sexyvoice` from PATH. On macOS or Linux, the shell installer also makes the binary available at `"${SEXYVOICE_INSTALL:-$HOME/.sexyvoice}/bin/sexyvoice"`. If the CLI is missing, direct the user to the [CLI guide](https://docs.sexyvoice.ai/guides/cli).

- Run `sexyvoice voices --json` to find a voice and its model and output formats. Use a model supported by `sexyvoice tts --help`.
- Save audio with `sexyvoice tts --voice achernar --model-id gpro38 --format wav -o intro.wav --json -- "Hello from SexyVoice"`. For text from a file, pass the file contents as the final argument. Use `"$(cat -- intro.md)"` in Bash or `(Get-Content -Raw -LiteralPath 'intro.md')` in PowerShell. Use the requested format and an explicit output path so playback does not start. Return the path to the user.
- If authentication fails, ask the user to run `sexyvoice login` in their terminal. For remote runners, use their secret settings to provide `SEXYVOICE_API_KEY`. Keep the key out of the conversation and command output.
