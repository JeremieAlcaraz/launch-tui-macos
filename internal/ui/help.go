package ui

import (
	"fmt"
	"strings"

	"launch-tui-macos/internal/launchd"
)

func renderHelpPane(styles uiStyles) string {
	lines := []string{
		styles.paneTitle.Render("Aide & légende"),
		"",
		fmt.Sprintf("%s running", styles.statusCell(launchd.StatusRunning)),
		fmt.Sprintf("%s loaded", styles.statusCell(launchd.StatusLoaded)),
		fmt.Sprintf("%s stopped", styles.statusCell(launchd.StatusStopped)),
		fmt.Sprintf("%s unloaded", styles.statusCell(launchd.StatusUnloaded)),
		fmt.Sprintf("%s error", styles.statusCell(launchd.StatusError)),
		"",
		"Navigation:",
		"  j/k or ↑/↓: bouger dans la liste",
		"  tab / shift+tab: changer d'onglet",
		"  r: refresh",
		"  l: load/unload",
		"  e: enable/disable",
		"  R: restart",
		"  ?: toggle aide",
		"  q: quitter",
	}
	return strings.Join(lines, "\n")
}
