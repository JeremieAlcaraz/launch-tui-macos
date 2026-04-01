package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"launch-tui-macos/internal/launchd"
)

type serviceAction int

const (
	actionToggleLoad serviceAction = iota
	actionToggleEnable
	actionRestart
	actionDeletePlist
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

func (m Model) deletePlist(ctx context.Context, service launchd.Service) error {
	_ = m.actions.Disable(ctx, service)
	if err := m.actions.Unload(ctx, service); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "no such process") {
			return err
		}
	}
	return launchd.MovePlistToTrash(service)
}

func (m Model) deletePlistCmd(service launchd.Service) tea.Cmd {
	return func() tea.Msg {
		if err := m.deletePlist(context.Background(), service); err != nil {
			return actionResultMsg{err: fmt.Errorf("Delete %s failed: %w", service.Label, err)}
		}
		return actionResultMsg{message: fmt.Sprintf("Deleted %s: ok", service.Label)}
	}
}
