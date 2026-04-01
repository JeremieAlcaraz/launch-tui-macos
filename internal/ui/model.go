package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"launch-tui-macos/internal/launchd"
)

const (
	tabAgents = iota
	tabDaemons
	tabDetails
)

type servicesLoadedMsg struct {
	services []launchd.Service
	err      error
}

type Model struct {
	width       int
	height      int
	tabs        []string
	activeTab   int
	selected    int
	loading     bool
	services    []launchd.Service
	lastErr     error
	lastRefresh time.Time
	catalog     *launchd.Catalog
}

func NewModel() Model {
	catalog, err := launchd.NewSystemCatalog()
	return Model{
		tabs:      []string{"Agents", "Daemons", "Details"},
		activeTab: tabAgents,
		loading:   true,
		catalog:   catalog,
		lastErr:   err,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadServicesCmd()
}

func (m Model) loadServicesCmd() tea.Cmd {
	return func() tea.Msg {
		if m.catalog == nil {
			return servicesLoadedMsg{err: fmt.Errorf("catalog unavailable: %w", m.lastErr)}
		}
		services, err := m.catalog.ListServices(context.Background())
		return servicesLoadedMsg{services: services, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case servicesLoadedMsg:
		m.loading = false
		m.lastErr = msg.err
		if msg.err == nil {
			m.services = msg.services
			m.lastRefresh = time.Now()
			m.ensureSelectedInRange()
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "l":
			m.activeTab = (m.activeTab + 1) % len(m.tabs)
			m.ensureSelectedInRange()
			return m, nil
		case "shift+tab", "h":
			m.activeTab = (m.activeTab - 1 + len(m.tabs)) % len(m.tabs)
			m.ensureSelectedInRange()
			return m, nil
		case "j", "down":
			if m.selected < len(m.currentServices())-1 {
				m.selected++
			}
			return m, nil
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
			return m, nil
		case "g":
			m.selected = 0
			return m, nil
		case "G":
			if n := len(m.currentServices()); n > 0 {
				m.selected = n - 1
			}
			return m, nil
		case "r":
			m.loading = true
			return m, m.loadServicesCmd()
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "initialisation de l'UI..."
	}

	header := renderTabs(m.tabs, m.activeTab, m.width)
	bodyHeight := max(4, m.height-4)

	left := m.renderListPane(bodyHeight)
	right := m.renderDetailsPane(bodyHeight)

	leftWidth := max(36, (m.width*42)/100)
	if leftWidth > m.width-20 {
		leftWidth = max(20, m.width/2)
	}

	body := renderSplit(left, right, leftWidth, m.width, bodyHeight)
	footer := m.renderFooter()

	return strings.Join([]string{header, body, footer}, "\n")
}

func (m Model) currentServices() []launchd.Service {
	out := make([]launchd.Service, 0, len(m.services))
	for _, s := range m.services {
		switch m.activeTab {
		case tabAgents:
			if s.Type == launchd.ServiceTypeAgent {
				out = append(out, s)
			}
		case tabDaemons:
			if s.Type == launchd.ServiceTypeDaemon {
				out = append(out, s)
			}
		default:
			out = append(out, s)
		}
	}
	return out
}

func (m Model) ensureSelectedInRange() {
	services := m.currentServices()
	if len(services) == 0 {
		m.selected = 0
		return
	}
	if m.selected >= len(services) {
		m.selected = len(services) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m Model) renderListPane(height int) string {
	if m.loading {
		return "Services\n\nChargement en cours..."
	}
	if m.lastErr != nil {
		return fmt.Sprintf("Services\n\nErreur: %v", m.lastErr)
	}

	services := m.currentServices()
	if len(services) == 0 {
		return "Services\n\nAucun service trouvé"
	}

	lines := []string{fmt.Sprintf("Services (%d)", len(services)), ""}
	visible := max(1, height-3)
	start := max(0, m.selected-visible+1)
	end := min(len(services), start+visible)

	for i := start; i < end; i++ {
		s := services[i]
		cursor := " "
		if i == m.selected {
			cursor = ">"
		}
		line := fmt.Sprintf("%s %s %-42s", cursor, s.Status.Emoji(), truncate(s.Label, 42))
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderDetailsPane(height int) string {
	services := m.currentServices()
	if len(services) == 0 {
		return "Détails\n\nSélectionne un service"
	}
	if m.selected >= len(services) {
		return "Détails\n\nSélection invalide"
	}

	s := services[m.selected]
	pid := "-"
	if s.PID != nil {
		pid = fmt.Sprintf("%d", *s.PID)
	}
	exit := "-"
	if s.LastExit != nil {
		exit = fmt.Sprintf("%d", *s.LastExit)
	}

	lines := []string{
		"Détails",
		"",
		fmt.Sprintf("Label     : %s", s.Label),
		fmt.Sprintf("Type      : %s", s.Type),
		fmt.Sprintf("Status    : %s %s", s.Status.Emoji(), s.Status),
		fmt.Sprintf("PID       : %s", pid),
		fmt.Sprintf("Last exit : %s", exit),
		fmt.Sprintf("Favorite  : %t", s.IsFavorite),
		fmt.Sprintf("Disabled  : %t", s.Disabled),
		"",
		"Plist path:",
		s.PlistPath,
	}

	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderFooter() string {
	count := len(m.currentServices())
	stamp := "never"
	if !m.lastRefresh.IsZero() {
		stamp = m.lastRefresh.Format("15:04:05")
	}
	return fmt.Sprintf("Tab:%s | Items:%d | Refresh:%s | j/k:move tab/shift+tab:tabs r:reload q:quit", m.tabs[m.activeTab], count, stamp)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return s[:maxLen]
	}
	return s[:maxLen-1] + "…"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
