package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderTabs(tabs []string, active int, width int, styles uiStyles) string {
	parts := make([]string, 0, len(tabs))
	for i, t := range tabs {
		if i == active {
			parts = append(parts, styles.tabActive.Render(t))
		} else {
			parts = append(parts, styles.tabInactive.Render(t))
		}
	}

	line := strings.Join(parts, " ")
	if extra := width - lipgloss.Width(line); extra > 0 {
		line += strings.Repeat(" ", extra)
	}
	return styles.tabBar.Width(width).Render(line)
}
