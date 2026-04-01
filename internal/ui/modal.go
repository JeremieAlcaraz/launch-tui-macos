package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderModal() string {
	if !m.modalVisible {
		return ""
	}

	title := m.styles.modalTitle.Render(m.modalTitle)
	body := m.styles.modalBody.Render(m.decorateModalText(m.modalMessage))
	hint := m.styles.muted.Render("") + m.styles.actionKey.Render("Enter") + m.styles.muted.Render("/") + m.styles.actionKey.Render("Esc") + m.styles.muted.Render(" to close")

	content := strings.Join([]string{title, "", body, "", hint}, "\n")
	style := m.styles.modal
	if m.modalIsError {
		style = m.styles.modalError
	}

	width := min(90, max(48, m.width-10))
	box := style.Width(width).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func conciseActionError(err error) string {
	raw := err.Error()
	lines := strings.Split(raw, "\n")
	if len(lines) == 0 {
		return raw
	}

	first := strings.TrimSpace(lines[0])
	if strings.Contains(raw, "Input/output error") {
		return fmt.Sprintf("%s\n\nService is probably already loaded, disabled, or rejected by launchctl.\nTip: press r then verify Disabled=true/false.", first)
	}
	if strings.Contains(raw, "No such process") {
		return fmt.Sprintf("%s\n\nThe service was not active in launchd (already unloaded).", first)
	}
	return first
}

func (m Model) decorateModalText(text string) string {
	out := text
	keywords := []string{
		"failed", "error", "Input/output error", "No such process", "disabled", "Disabled=true/false", "launchctl", "root", "sudo",
	}
	actions := []string{"load", "unload", "enable", "disable", "restart", "r", "e", "l", "R", "y", "n"}

	for _, k := range keywords {
		out = strings.ReplaceAll(out, k, m.styles.keyword.Render(k))
	}
	for _, a := range actions {
		out = strings.ReplaceAll(out, "'"+a+"'", m.styles.actionKey.Render("'"+a+"'"))
		out = strings.ReplaceAll(out, " "+a+" ", " "+m.styles.actionKey.Render(a)+" ")
		out = strings.ReplaceAll(out, " "+a+"\n", " "+m.styles.actionKey.Render(a)+"\n")
	}
	return out
}
