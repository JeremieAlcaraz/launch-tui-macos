package ui

import (
	"github.com/charmbracelet/lipgloss"

	"launch-tui-macos/internal/launchd"
	"launch-tui-macos/internal/theme"
)

type uiStyles struct {
	app         lipgloss.Style
	tabBar      lipgloss.Style
	tabActive   lipgloss.Style
	tabInactive lipgloss.Style
	paneLeft    lipgloss.Style
	paneRight   lipgloss.Style
	paneTitle   lipgloss.Style
	footer      lipgloss.Style
	muted       lipgloss.Style
	error       lipgloss.Style
	selectedRow lipgloss.Style
	modal       lipgloss.Style
	modalError  lipgloss.Style
	modalTitle  lipgloss.Style
	modalBody   lipgloss.Style
	keyword     lipgloss.Style
	actionKey   lipgloss.Style
	logInfo     lipgloss.Style
	logWarn     lipgloss.Style
	logError    lipgloss.Style
	logDebug    lipgloss.Style
	status      map[launchd.ServiceStatus]lipgloss.Style
}

func defaultStyles() uiStyles {
	return uiStyles{
		app:         lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéText)).Background(lipgloss.Color(theme.FrappéBase)),
		tabBar:      lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéSubtext)).Background(lipgloss.Color(theme.FrappéMantle)).Padding(0, 1),
		tabActive:   lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéCrust)).Background(lipgloss.Color(theme.FrappéMauve)).Bold(true).Padding(0, 1),
		tabInactive: lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéText)).Background(lipgloss.Color(theme.FrappéSurface)).Padding(0, 1),
		paneLeft: lipgloss.NewStyle().
			Foreground(lipgloss.Color(theme.FrappéText)).
			Background(lipgloss.Color(theme.FrappéBase)).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color(theme.FrappéSurface)).
			BorderRight(true).Padding(0, 1),
		paneRight: lipgloss.NewStyle().
			Foreground(lipgloss.Color(theme.FrappéText)).
			Background(lipgloss.Color(theme.FrappéBase)).
			Padding(0, 1),
		paneTitle:   lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéLavender)).Bold(true),
		footer:      lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéText)).Background(lipgloss.Color(theme.FrappéMantle)).Padding(0, 1),
		muted:       lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéSubtext)),
		error:       lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéRed)).Bold(true),
		selectedRow: lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéText)).Background(lipgloss.Color(theme.FrappéSurface)).Bold(true),
		modal: lipgloss.NewStyle().
			Foreground(lipgloss.Color(theme.FrappéText)).
			Background(lipgloss.Color(theme.FrappéMantle)).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(theme.FrappéMauve)).
			Padding(1, 2),
		modalError: lipgloss.NewStyle().
			Foreground(lipgloss.Color(theme.FrappéText)).
			Background(lipgloss.Color(theme.FrappéMantle)).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(theme.FrappéRed)).
			Padding(1, 2),
		modalTitle: lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéLavender)).Bold(true),
		modalBody:  lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéText)),
		keyword:    lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéYellow)).Bold(true),
		actionKey:  lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéMauve)).Bold(true),
		logInfo:    lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéSky)),
		logWarn:    lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéYellow)).Bold(true),
		logError:   lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéRed)).Bold(true),
		logDebug:   lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéLavender)),
		status: map[launchd.ServiceStatus]lipgloss.Style{
			launchd.StatusRunning:  lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéGreen)).Bold(true),
			launchd.StatusLoaded:   lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéYellow)).Bold(true),
			launchd.StatusStopped:  lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéPeach)).Bold(true),
			launchd.StatusUnloaded: lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéSubtext)),
			launchd.StatusError:    lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéRed)).Bold(true),
			launchd.StatusUnknown:  lipgloss.NewStyle().Foreground(lipgloss.Color(theme.FrappéSapphire)),
		},
	}
}

func (s uiStyles) statusCell(status launchd.ServiceStatus) string {
	style, ok := s.status[status]
	if !ok {
		style = s.muted
	}
	return style.Render(status.Emoji())
}
