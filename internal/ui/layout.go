package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderSplit(left, right string, leftWidth, totalWidth, height int, styles uiStyles) string {
	rightWidth := max(10, totalWidth-leftWidth)

	leftLines := normalizeBlock(left, leftWidth-2, height)
	rightLines := normalizeBlock(right, rightWidth-2, height)

	leftBlock := strings.Join(leftLines, "\n")
	rightBlock := strings.Join(rightLines, "\n")

	leftPane := styles.paneLeft.Width(leftWidth).Height(height).Render(leftBlock)
	rightPane := styles.paneRight.Width(rightWidth).Height(height).Render(rightBlock)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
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
