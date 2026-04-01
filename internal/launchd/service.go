package launchd

type ServiceType string

const (
	ServiceTypeAgent  ServiceType = "agent"
	ServiceTypeDaemon ServiceType = "daemon"
)

type Service struct {
	Label      string
	PlistPath  string
	Type       ServiceType
	Status     ServiceStatus
	PID        *int
	LastExit   *int
	Disabled   bool
	IsFavorite bool
}

func (s Service) IsRunning() bool {
	return s.Status == StatusRunning && s.PID != nil
}

func (s Service) IsLoaded() bool {
	return s.Status == StatusLoaded || s.Status == StatusRunning || s.Status == StatusError || s.Status == StatusStopped
}

func (s Service) IsHealthy() bool {
	return s.Status == StatusRunning || s.Status == StatusLoaded
}
