package ui

import (
	"fmt"
	"strings"

	"launch-tui-macos/internal/launchd"
)

func renderHelpPane(styles uiStyles) string {
	lines := []string{
		styles.paneTitle.Render("Help & legend"),
		"",
		fmt.Sprintf("%s running", styles.statusCell(launchd.StatusRunning)),
		fmt.Sprintf("%s loaded", styles.statusCell(launchd.StatusLoaded)),
		fmt.Sprintf("%s stopped", styles.statusCell(launchd.StatusStopped)),
		fmt.Sprintf("%s unloaded", styles.statusCell(launchd.StatusUnloaded)),
		fmt.Sprintf("%s error", styles.statusCell(launchd.StatusError)),
		"",
		"Navigation:",
		"  j/k or ↑/↓: move in list",
		"  tab / shift+tab: switch tab",
		"  /: fuzzy search",
		"  s: toggle sort (operational/alphabetical)",
		"  r: refresh",
		"  l: load/unload",
		"  e: enable/disable",
		"  R: restart",
		"  v: toggle logs preview",
		"  L: toggle live logs (when preview is open)",
		"  o: open plist in $EDITOR",
		"  d: delete plist (move to Trash, root required for daemons)",
		"  ?: toggle help",
		"  q: quit",
		"",
		"Search mode:",
		"  type to filter, enter to keep, esc to clear",
	}
	return strings.Join(lines, "\n")
}
