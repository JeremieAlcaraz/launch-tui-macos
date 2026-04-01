package ui

import "strings"

func renderTabs(tabs []string, active int, width int) string {
	parts := make([]string, 0, len(tabs))
	for i, t := range tabs {
		if i == active {
			parts = append(parts, "["+t+"]")
		} else {
			parts = append(parts, " "+t+" ")
		}
	}

	line := strings.Join(parts, " ")
	if len(line) < width {
		line += strings.Repeat("─", width-len(line))
	}
	return line
}
