# launch-tui-macos

A Terminal User Interface to manage macOS LaunchAgents and LaunchDaemons, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss).

I built this because I was tired of hunting through folders and `launchctl` output just to know what was running, what was broken, and which plist belonged to what. I wanted a fast, visual, opinionated TUI that shows the important services first and lets me act on them immediately.

## Demo

![Demo](assets/gif-launch-tui.gif)

## Stack

- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea) (Elm-style architecture)
- **Styling:** [Lipgloss](https://github.com/charmbracelet/lipgloss)

## Installation

### Go install

```bash
go install github.com/jeremiealcaraz/launch-tui-macos@latest
```

### Homebrew

```bash
brew tap jeremiealcaraz/homebrew-tap
brew install launch-tui-macos
```

### GitHub Releases

1. Download the latest release from: https://github.com/JeremieAlcaraz/launch-tui-macos/releases
2. Extract the archive and move the binary to your PATH:

```bash
tar -xzf launch-tui-macos_*.tar.gz
mv launch-tui-macos /usr/local/bin/
```

## Features

- List all LaunchAgents and LaunchDaemons across the system
- Operational sorting (errors first, then running, loaded, etc.)
- Fuzzy search (`/`) with instant filtering
- Split-pane TUI with tabs (Agents | Daemons | Details)
- Service actions: load/unload, enable/disable, restart
- Open plist in `$EDITOR`
- Delete plist (move to Trash with confirmation)
- Logs preview (stdout/stderr) + opt-in live mode
- Status legend and help screen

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

## Status legend (services)

- 🟢 **running**: service loaded and currently running with an active process (PID present).
- 🟡 **loaded**: service registered in launchd, currently idle, waiting next trigger or schedule.
- 🟠 **stopped**: service known by launchd but stopped after previous execution cycle.
- ⚪ **unloaded**: service not loaded in launchd namespace; plist exists but inactive now.
- 🔴 **error**: launchd reports failure status or non-zero exit code on last run.
- ❔ **unknown**: runtime state not yet resolved or unavailable from current query.

## Action glossary (simple definitions)

- **Load**: Register plist into launchd and make service available for execution triggers.
- **Unload**: Remove service from launchd namespace, stopping and deregistering current job state.
- **Enable**: Allow launchd to run this job when its triggers are satisfied.
- **Disable**: Prevent launchd from running this job until manually re-enabled later.
- **Restart**: Stop service immediately, then load it again to apply fresh state.

## Keyboard shortcuts (current)

- `j`/`k` or `↑`/`↓`: move in list
- `tab` / `shift+tab`: switch tabs
- `s`: toggle sorting mode
- `/`: fuzzy search
- `l`: load/unload selected service
- `e`: enable/disable selected service
- `R`: restart selected service
- `o`: open plist in `$EDITOR`
- `d`: delete plist (move to Trash)
- `v`: toggle logs preview
- `L`: toggle live logs
- `r`: refresh statuses
- `?`: open help + legend
- `q`: quit

## License

This project is licensed under the [MIT License](./LICENSE).
