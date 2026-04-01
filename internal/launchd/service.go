package launchd

type ServiceType string

const (
	ServiceTypeAgent  ServiceType = "agent"
	ServiceTypeDaemon ServiceType = "daemon"
)

type ServiceStatus string

const (
	StatusRunning  ServiceStatus = "running"
	StatusStopped  ServiceStatus = "stopped"
	StatusLoaded   ServiceStatus = "loaded"
	StatusUnloaded ServiceStatus = "unloaded"
	StatusUnknown  ServiceStatus = "unknown"
)

type Service struct {
	Label      string
	PlistPath  string
	Type       ServiceType
	Status     ServiceStatus
	PID        *int
	LastExit   *int
	IsFavorite bool
}
