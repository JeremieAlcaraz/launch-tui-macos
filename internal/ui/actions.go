package ui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"launch-tui-macos/internal/launchd"
)

type serviceAction int

const (
	actionToggleLoad serviceAction = iota
	actionToggleEnable
	actionRestart
)

type actionResultMsg struct {
	message string
	err     error
}

func (m Model) selectedService() (launchd.Service, bool) {
	services := m.currentServices()
	if len(services) == 0 || m.selected >= len(services) {
		return launchd.Service{}, false
	}
	return services[m.selected], true
}

func (m Model) performActionCmd(action serviceAction) tea.Cmd {
	service, ok := m.selectedService()
	if !ok {
		return func() tea.Msg { return actionResultMsg{err: fmt.Errorf("no service selected")} }
	}

	return func() tea.Msg {
		var err error
		var msg string

		switch action {
		case actionToggleLoad:
			if service.IsLoaded() {
				err = m.actions.Unload(context.Background(), service)
				msg = "Unload"
			} else {
				err = m.actions.Load(context.Background(), service)
				msg = "Load"
				if err == nil && service.Disabled {
					msg = "Load (warning: service is disabled, press 'e' to enable)"
				}
			}
		case actionToggleEnable:
			if service.Disabled {
				err = m.actions.Enable(context.Background(), service)
				msg = "Enable"
			} else {
				err = m.actions.Disable(context.Background(), service)
				msg = "Disable"
			}
		case actionRestart:
			err = m.actions.Restart(context.Background(), service)
			msg = "Restart"
		default:
			err = fmt.Errorf("unknown action")
		}

		if err != nil {
			return actionResultMsg{err: fmt.Errorf("%s %s failed: %w", msg, service.Label, err)}
		}
		return actionResultMsg{message: fmt.Sprintf("%s %s: ok", msg, service.Label)}
	}
}
