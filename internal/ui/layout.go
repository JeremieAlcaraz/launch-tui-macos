package ui

import "strings"

func renderSplit(left, right string, leftWidth, totalWidth, height int) string {
	separator := " │ "
	rightWidth := max(10, totalWidth-leftWidth-len(separator))

	leftLines := normalizeBlock(left, leftWidth, height)
	rightLines := normalizeBlock(right, rightWidth, height)

	lines := make([]string, 0, height)
	for i := 0; i < height; i++ {
		line := padRight(leftLines[i], leftWidth) + separator + padRight(rightLines[i], rightWidth)
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func normalizeBlock(block string, width, height int) []string {
	raw := strings.Split(block, "\n")
	out := make([]string, 0, height)

	for _, line := range raw {
		if len(out) >= height {
			break
		}
		out = append(out, truncate(line, width))
	}

	for len(out) < height {
		out = append(out, "")
	}

	return out
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
