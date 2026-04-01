package ui

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"launch-tui-macos/internal/launchd"
	"launch-tui-macos/internal/search"
)

const (
	tabAgents = iota
	tabDaemons
	tabDetails
)

type sortMode string

const (
	sortOperational sortMode = "operational"
	sortAlphabetic  sortMode = "alphabetical"
)

type servicesLoadedMsg struct {
	services []launchd.Service
	err      error
}

type logsLoadedMsg struct {
	label     string
	stdout    []string
	stderr    []string
	args      []string
	sourceHint string
	err       error
}

type liveTickMsg struct{}

type Model struct {
	width       int
	height      int
	tabs        []string
	activeTab   int
	selected    int
	loading     bool
	showHelp      bool
	showLogs      bool
	liveLogs      bool
	isRoot        bool
	searchMode    bool
	searchQuery   string
	sortMode      sortMode
	services      []launchd.Service
	stdoutPreview    []string
	stderrPreview    []string
	programArgs      []string
	sourceHint       string
	logsErr          string
	logsSnapshotFor  string
	lastErr       error
	lastAction    string
	modalVisible  bool
	modalIsError  bool
	modalTitle    string
	modalMessage  string
	confirmDelete bool
	deleteTarget  launchd.Service
	lastRefresh   time.Time
	logsLoadedAt  time.Time
	catalog     *launchd.Catalog
	actions     launchd.ActionManager
	styles       uiStyles
	logFormatter logFormatter
}

func NewModel() Model {
	catalog, err := launchd.NewSystemCatalog()
	styles := defaultStyles()
	return Model{
		tabs:         []string{"Agents", "Daemons", "Details"},
		activeTab:    tabAgents,
		sortMode:     sortOperational,
		loading:      true,
		catalog:      catalog,
		actions:      launchd.NewActionManager(),
		lastErr:      err,
		styles:       styles,
		logFormatter: newLogFormatter(styles),
		isRoot:       os.Geteuid() == 0,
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

func (m Model) loadLogsCmd() tea.Cmd {
	service, ok := m.selectedService()
	if !ok {
		return func() tea.Msg { return logsLoadedMsg{err: fmt.Errorf("no service selected")} }
	}
	label := service.Label

	return func() tea.Msg {
		paths, err := launchd.ReadLogPaths(service.PlistPath)
		if err != nil {
			return logsLoadedMsg{label: label, err: err}
		}

		args, _ := launchd.ReadProgramArguments(service.PlistPath)
		source := launchd.InferSourceFromArgs(args)

		var outLines []string
		if paths.Stdout != "" {
			outLines, err = launchd.TailLines(paths.Stdout, 10)
			if err != nil {
				outLines = []string{fmt.Sprintf("stdout: %v", err)}
			}
		} else {
			outLines = []string{"stdout: no StandardOutPath configured"}
		}

		var errLines []string
		if paths.Stderr != "" {
			errLines, err = launchd.TailLines(paths.Stderr, 10)
			if err != nil {
				errLines = []string{fmt.Sprintf("stderr: %v", err)}
			}
		} else {
			errLines = []string{"stderr: no StandardErrorPath configured"}
		}

		return logsLoadedMsg{label: label, stdout: outLines, stderr: errLines, args: args, sourceHint: source}
	}
}

func nextLiveTickCmd() tea.Cmd {
	return tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg { return liveTickMsg{} })
}

func (m Model) loadLogsSnapshotIfNeeded() tea.Cmd {
	service, ok := m.selectedService()
	if !ok {
		return nil
	}
	if m.logsSnapshotFor == service.Label {
		return nil
	}
	return m.loadLogsCmd()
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
			if m.showLogs {
				cmds := []tea.Cmd{m.loadLogsCmd()}
				if m.liveLogs {
					cmds = append(cmds, nextLiveTickCmd())
				}
				return m, tea.Batch(cmds...)
			}
		}
		return m, nil

	case logsLoadedMsg:
		m.stdoutPreview = msg.stdout
		m.stderrPreview = msg.stderr
		m.programArgs = msg.args
		m.sourceHint = msg.sourceHint
		m.logsLoadedAt = time.Now()
		m.logsSnapshotFor = msg.label
		if msg.err != nil {
			m.logsErr = msg.err.Error()
		} else {
			m.logsErr = ""
		}
		return m, nil

	case liveTickMsg:
		if m.showLogs && m.liveLogs {
			return m, tea.Batch(m.loadLogsCmd(), nextLiveTickCmd())
		}
		return m, nil

	case actionResultMsg:
		if msg.err != nil {
			m.lastAction = m.styles.error.Render("action failed")
			m.modalVisible = true
			m.modalIsError = true
			m.modalTitle = "Action failed"
			m.modalMessage = conciseActionError(msg.err)
			return m, nil
		}
		m.lastAction = msg.message
		m.loading = true
		return m, m.loadServicesCmd()

	case tea.KeyMsg:
		if m.modalVisible {
			if m.confirmDelete {
				switch msg.String() {
				case "y":
					m.modalVisible = false
					m.confirmDelete = false
					return m, m.deletePlistCmd(m.deleteTarget)
				case "n", "esc":
					m.modalVisible = false
					m.confirmDelete = false
					return m, nil
				}
			}
			switch msg.String() {
			case "enter", "esc":
				m.modalVisible = false
				return m, nil
			}
		}
		if m.searchMode {
			switch msg.String() {
			case "esc":
				m.searchMode = false
				m.searchQuery = ""
				m.ensureSelectedInRange()
				return m, nil
			case "enter":
				m.searchMode = false
				m.ensureSelectedInRange()
				return m, nil
			case "backspace":
				if len(m.searchQuery) > 0 {
					runes := []rune(m.searchQuery)
					m.searchQuery = string(runes[:len(runes)-1])
					m.selected = 0
				}
				m.ensureSelectedInRange()
				return m, nil
			}
			if len(msg.Runes) > 0 {
				m.searchQuery += string(msg.Runes)
				m.selected = 0
				m.ensureSelectedInRange()
				return m, nil
			}
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "right":
			m.activeTab = (m.activeTab + 1) % len(m.tabs)
			m.ensureSelectedInRange()
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "shift+tab", "left":
			m.activeTab = (m.activeTab - 1 + len(m.tabs)) % len(m.tabs)
			m.ensureSelectedInRange()
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "j", "down":
			if m.selected < len(m.currentServices())-1 {
				m.selected++
			}
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "g":
			m.selected = 0
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "G":
			if n := len(m.currentServices()); n > 0 {
				m.selected = n - 1
			}
			if m.showLogs {
				return m, m.loadLogsCmd()
			}
			return m, m.loadLogsSnapshotIfNeeded()
		case "r":
			m.loading = true
			return m, m.loadServicesCmd()
		case "l":
			if cmd, blocked := m.guardRoot(actionToggleLoad); blocked {
				return m, cmd
			}
			return m, m.performActionCmd(actionToggleLoad)
		case "e":
			if cmd, blocked := m.guardRoot(actionToggleEnable); blocked {
				return m, cmd
			}
			return m, m.performActionCmd(actionToggleEnable)
		case "R":
			if cmd, blocked := m.guardRoot(actionRestart); blocked {
				return m, cmd
			}
			return m, m.performActionCmd(actionRestart)
		case "o":
			return m, m.openEditorCmd()
		case "d":
			if cmd, blocked := m.guardRoot(actionDeletePlist); blocked {
				return m, cmd
			}
			service, ok := m.selectedService()
			if !ok {
				return m, nil
			}
			m.modalVisible = true
			m.modalIsError = false
			m.confirmDelete = true
			m.deleteTarget = service
			m.modalTitle = "Confirm delete"
			m.modalMessage = fmt.Sprintf("%s\n\nThis will unload + disable the service and move its plist to ~/.Trash.\nPress y to confirm, n to cancel.", service.Label)
			return m, nil
		case "/":
			m.searchMode = true
			m.searchQuery = ""
			m.selected = 0
			return m, nil
		case "v":
			m.showLogs = !m.showLogs
			if !m.showLogs {
				m.liveLogs = false
				return m, nil
			}
			return m, m.loadLogsCmd()
		case "L":
			if !m.showLogs {
				m.showLogs = true
				m.liveLogs = true
				return m, tea.Batch(m.loadLogsCmd(), nextLiveTickCmd())
			}
			m.liveLogs = !m.liveLogs
			if m.liveLogs {
				return m, tea.Batch(m.loadLogsCmd(), nextLiveTickCmd())
			}
			return m, nil
		case "s":
			if m.sortMode == sortOperational {
				m.sortMode = sortAlphabetic
			} else {
				m.sortMode = sortOperational
			}
			m.selected = 0
			m.ensureSelectedInRange()
			return m, nil
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return m.styles.muted.Render("Initializing UI...")
	}

	header := renderTabs(m.tabs, m.activeTab, m.width, m.styles)
	footerLines := 3
	bodyHeight := max(4, m.height-(footerLines+1))

	left := m.renderListPane(bodyHeight)
	right := m.renderDetailsPane(bodyHeight)

	leftWidth := max(36, (m.width*42)/100)
	if leftWidth > m.width-20 {
		leftWidth = max(20, m.width/2)
	}

	body := renderSplit(left, right, leftWidth, m.width, bodyHeight, m.styles)
	footer := m.styles.footer.Width(m.width).Render(m.renderFooter())

	base := m.styles.app.Render(strings.Join([]string{header, body, footer}, "\n"))
	if m.modalVisible {
		return m.renderModal()
	}
	return base
}

func (m Model) currentServices() []launchd.Service {
	out := make([]launchd.Service, 0, len(m.services))
	for _, s := range m.services {
		matchesTab := false
		switch m.activeTab {
		case tabAgents:
			matchesTab = s.Type == launchd.ServiceTypeAgent
		case tabDaemons:
			matchesTab = s.Type == launchd.ServiceTypeDaemon
		default:
			matchesTab = true
		}
		if !matchesTab {
			continue
		}
		if m.searchQuery != "" && !search.MatchFuzzy(m.searchQuery, s.Label) {
			continue
		}
		out = append(out, s)
	}

	sort.SliceStable(out, func(i, j int) bool {
		a := out[i]
		b := out[j]

		if a.IsFavorite != b.IsFavorite {
			return a.IsFavorite
		}

		if m.sortMode == sortOperational {
			ra := statusRank(a.Status)
			rb := statusRank(b.Status)
			if ra != rb {
				return ra < rb
			}
		}

		if a.Label == b.Label {
			return a.PlistPath < b.PlistPath
		}
		return a.Label < b.Label
	})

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
	title := m.styles.paneTitle.Render(fmt.Sprintf("Services (%d)", len(m.currentServices())))
	if m.loading {
		return title + "\n\n" + m.styles.muted.Render("Loading services...")
	}
	if m.lastErr != nil {
		return title + "\n\n" + m.styles.error.Render(fmt.Sprintf("Error: %v", m.lastErr))
	}

	services := m.currentServices()
	if len(services) == 0 {
		return title + "\n\n" + m.styles.muted.Render("No services found")
	}

	lines := []string{title}
	if m.searchMode {
		lines = append(lines, m.styles.paneTitle.Render("/"+m.searchQuery+"_") )
	} else if m.searchQuery != "" {
		lines = append(lines, m.styles.muted.Render("filter: /"+m.searchQuery))
	}
	lines = append(lines, "")
	visible := max(1, height-3)
	start := max(0, m.selected-visible+1)
	end := min(len(services), start+visible)

	for i := start; i < end; i++ {
		s := services[i]
		line := fmt.Sprintf("%s %-42s", m.styles.statusCell(s.Status), truncate(s.Label, 42))
		if i == m.selected {
			line = m.styles.selectedRow.Render("> " + line)
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderDetailsPane(height int) string {
	if m.showHelp {
		return renderHelpPane(m.styles)
	}
	services := m.currentServices()
	if len(services) == 0 {
		return m.styles.paneTitle.Render("Details") + "\n\n" + m.styles.muted.Render("Select a service")
	}
	if m.selected >= len(services) {
		return m.styles.paneTitle.Render("Details") + "\n\n" + m.styles.error.Render("Invalid selection")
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

	lastRunAt, lastRunStatus := m.computeLastRun(s)

	source := m.sourceHint
	if source == "" {
		source = "-"
	}

	lines := []string{
		m.styles.paneTitle.Render("Details"),
		"",
		fmt.Sprintf("Label     : %s", s.Label),
		fmt.Sprintf("Type      : %s", s.Type),
		fmt.Sprintf("Source    : %s", source),
		fmt.Sprintf("Privileges: %s", m.privilegeLabel()),
		fmt.Sprintf("Status    : %s %s", m.styles.statusCell(s.Status), s.Status),
		fmt.Sprintf("PID       : %s", pid),
		fmt.Sprintf("Last exit : %s", exit),
		fmt.Sprintf("Last run  : %s", lastRunAt),
		fmt.Sprintf("Last run status : %s", lastRunStatus),
		fmt.Sprintf("Favorite  : %t", s.IsFavorite),
		fmt.Sprintf("Disabled  : %t", s.Disabled),
		"",
		m.styles.paneTitle.Render("Plist path:"),
		s.PlistPath,
	}

	if m.showLogs {
		live := "OFF"
		if m.liveLogs {
			live = "ON"
		}
		stamp := "never"
		if !m.logsLoadedAt.IsZero() {
			stamp = m.logsLoadedAt.Format("15:04:05")
		}
		lines = append(lines,
			"",
			m.styles.paneTitle.Render(fmt.Sprintf("Logs preview (last 10 lines, live:%s, updated:%s)", live, stamp)),
			m.styles.muted.Render("formatter: ")+m.styles.actionKey.Render(m.logFormatter.Name()),
		)
		if m.logsErr != "" {
			lines = append(lines, m.styles.error.Render("log error: "+m.logsErr))
		}
		lines = append(lines, m.styles.muted.Render("stdout:"))
		if len(m.stdoutPreview) == 0 {
			lines = append(lines, m.styles.muted.Render("  (empty)"))
		} else {
			for _, line := range m.stdoutPreview {
				formatted := m.logFormatter.Format(truncate(line, 90), "stdout")
				lines = append(lines, "  "+formatted)
			}
		}
		lines = append(lines, m.styles.muted.Render("stderr:"))
		if len(m.stderrPreview) == 0 {
			lines = append(lines, m.styles.muted.Render("  (empty)"))
		} else {
			for _, line := range m.stderrPreview {
				formatted := m.logFormatter.Format(truncate(line, 90), "stderr")
				lines = append(lines, "  "+formatted)
			}
		}
	} else {
		lines = append(lines,
			"",
			m.styles.muted.Render("Press v to open logs preview (on-demand). Press L for live mode."),
		)
	}

	lines = append(lines,
		"",
		m.styles.muted.Render("Press ? for shortcuts and status legend"),
	)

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
	action := m.lastAction
	if action == "" {
		action = "ready"
	}
	formatter := "go"
	if m.logFormatter != nil {
		formatter = m.logFormatter.Name()
	}

	searchState := "search:/"
	if m.searchMode {
		searchState = "SEARCH active (enter apply, esc clear)"
	}

	line1 := fmt.Sprintf("Tab:%s  Items:%d  Sort:%s  Refresh:%s  fmt:%s  root:%t  %s  %s", m.tabs[m.activeTab], count, m.sortMode, stamp, formatter, m.isRoot, action, searchState)
	line2 := fmt.Sprintf("%s move  %s tabs  %s sort  %s load  %s enable  %s restart  %s refresh",
		m.styles.actionKey.Render("j/k"),
		m.styles.actionKey.Render("tab/shift+tab"),
		m.styles.actionKey.Render("s"),
		m.styles.actionKey.Render("l"),
		m.styles.actionKey.Render("e"),
		m.styles.actionKey.Render("R"),
		m.styles.actionKey.Render("r"),
	)
	line3 := fmt.Sprintf("%s logs  %s live  %s open  %s delete  %s help  %s quit",
		m.styles.actionKey.Render("v"),
		m.styles.actionKey.Render("L"),
		m.styles.actionKey.Render("o"),
		m.styles.actionKey.Render("d"),
		m.styles.actionKey.Render("?"),
		m.styles.actionKey.Render("q"),
	)

	maxWidth := max(40, m.width-4)
	line1 = truncate(line1, maxWidth)
	line2 = truncate(line2, maxWidth)
	line3 = truncate(line3, maxWidth)
	return line1 + "\n" + line2 + "\n" + line3
}

func shorten(s string, maxLen int) string {
	if lipgloss.Width(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return truncate(s, maxLen)
}

func truncate(s string, maxLen int) string {
	if lipgloss.Width(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return ""
	}

	const ellipsis = "…"
	out := ""
	for _, r := range s {
		next := out + string(r)
		if lipgloss.Width(next+ellipsis) > maxLen {
			break
		}
		out = next
	}
	return out + ellipsis
}

func statusRank(s launchd.ServiceStatus) int {
	switch s {
	case launchd.StatusError:
		return 0
	case launchd.StatusRunning:
		return 1
	case launchd.StatusLoaded:
		return 2
	case launchd.StatusStopped:
		return 3
	case launchd.StatusUnloaded:
		return 4
	default:
		return 5
	}
}

func (m Model) privilegeLabel() string {
	if m.isRoot {
		return "root"
	}
	return "user"
}

func (m Model) guardRoot(action serviceAction) (tea.Cmd, bool) {
	service, ok := m.selectedService()
	if !ok {
		return nil, false
	}

	requiresRoot := service.Type == launchd.ServiceTypeDaemon
	if action == actionDeletePlist && service.Type == launchd.ServiceTypeAgent {
		return nil, false
	}
	if !requiresRoot || m.isRoot {
		return nil, false
	}

	m.modalVisible = true
	m.modalIsError = true
	m.confirmDelete = false
	m.modalTitle = "Root required"
	m.modalMessage = "This action requires root privileges (sudo) for LaunchDaemons.\nRun the app with sudo and try again."
	return nil, true
}

func (m Model) computeLastRun(service launchd.Service) (string, string) {
	latestAt := time.Time{}
	latestLine := ""
	latestSource := ""

	parseLine := func(line string, source string) {
		if len(line) < 19 {
			return
		}
		ts, err := time.Parse("2006-01-02 15:04:05", line[:19])
		if err != nil {
			return
		}
		if latestAt.IsZero() || ts.After(latestAt) {
			latestAt = ts
			latestLine = line
			latestSource = source
		}
	}

	for _, line := range m.stdoutPreview {
		parseLine(line, "stdout")
	}
	for _, line := range m.stderrPreview {
		parseLine(line, "stderr")
	}

	status := "UNKNOWN"
	if service.LastExit != nil {
		if *service.LastExit == 0 {
			status = "OK"
		} else {
			status = "ERROR"
		}
	}

	if latestSource == "stderr" || strings.Contains(strings.ToUpper(latestLine), "[ERROR]") {
		status = "ERROR"
	}

	if latestAt.IsZero() {
		if status == "UNKNOWN" {
			return "-", "-"
		}
		return "-", status
	}

	return latestAt.Format("2006-01-02 15:04:05"), status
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
