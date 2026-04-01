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
	body := m.styles.modalBody.Render(m.modalMessage)
	hint := m.styles.muted.Render("Enter/Esc pour fermer")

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
		return fmt.Sprintf("%s\n\nService probablement déjà chargé, désactivé, ou rejeté par launchctl.\nConseil: appuie sur 'r' puis vérifie Disabled=true/false.", first)
	}
	if strings.Contains(raw, "No such process") {
		return fmt.Sprintf("%s\n\nLe service n'était pas actif dans launchd (déjà unload).", first)
	}
	return first
}
