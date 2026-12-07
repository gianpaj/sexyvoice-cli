# Agent Note: Install SexyVoice for coding agents

Status: implemented — the CLI installs a shared skill and checks credentials against the voice catalog

## Problem

Coding agents need to discover how to generate speech. Installing the CLI and signing in leaves each user to teach their agent the same commands.

## Decision

The CLI ships a skill it installs once in the user's shared skills directory. Clients with separate directories link to that copy. The installer uses the existing CLI login and API key configuration, then lists voices to check access without charging for speech.

## Alternatives considered

- A package manager for the skill would delegate agent directory handling and add a Node requirement to the default install.
- An MCP server would make speech a named tool. Local coding agents can run the CLI directly, which covers the initial setup without a server or a second auth flow.

## Consequences

CLI releases carry the matching skill. The CLI owns its supported agent paths and uses the same credentials for interactive and agent use.
