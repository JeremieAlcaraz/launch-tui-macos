# launch-tui-macos

A Terminal User Interface to manage macOS LaunchAgents and LaunchDaemons, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss).

## Overview

macOS uses `launchd` to manage system and user services via plist files. This TUI provides an interactive way to:

- List, inspect, enable/disable, load/unload agents and daemons
- View plist configuration and service status
- Manage services without memorizing `launchctl` commands

## Tech Stack

- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea) (Elm-style architecture)
- **Styling:** [Lipgloss](https://github.com/charmbracelet/lipgloss)

## Status

🚧 Specification in progress — see [SPEC.md](./SPEC.md)

## Project Structure

```text
cmd/launch-tui-macos/     # app entrypoint
internal/app/             # bootstrap Bubble Tea program
internal/ui/              # Bubble Tea model/update/view
internal/launchd/         # launchd domain models + integrations
internal/favorites/       # favorites persistence
internal/search/          # fuzzy search helpers
internal/theme/           # Catppuccin Frappé tokens
```

## Run (scaffold)

```bash
go mod tidy
go run ./cmd/launch-tui-macos
```

## License

This project is licensed under the [MIT License](./LICENSE).
