package app

import tea "github.com/charmbracelet/bubbletea"

import "launch-tui-macos/internal/ui"

func Run() error {
	m := ui.NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
