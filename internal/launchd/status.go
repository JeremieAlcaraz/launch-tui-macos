package launchd

type ServiceStatus string

const (
	StatusRunning  ServiceStatus = "running"
	StatusLoaded   ServiceStatus = "loaded"
	StatusStopped  ServiceStatus = "stopped"
	StatusUnloaded ServiceStatus = "unloaded"
	StatusError    ServiceStatus = "error"
	StatusUnknown  ServiceStatus = "unknown"
)

func (s ServiceStatus) IsValid() bool {
	switch s {
	case StatusRunning, StatusLoaded, StatusStopped, StatusUnloaded, StatusError, StatusUnknown:
		return true
	default:
		return false
	}
}

func (s ServiceStatus) Emoji() string {
	switch s {
	case StatusRunning:
		return "🟢"
	case StatusLoaded:
		return "🟡"
	case StatusStopped:
		return "🟠"
	case StatusUnloaded:
		return "⚪"
	case StatusError:
		return "🔴"
	default:
		return "❔"
	}
}

func (s ServiceStatus) Tone() string {
	switch s {
	case StatusRunning:
		return "success"
	case StatusLoaded:
		return "warning"
	case StatusStopped:
		return "warning"
	case StatusUnloaded:
		return "muted"
	case StatusError:
		return "danger"
	default:
		return "info"
	}
}
