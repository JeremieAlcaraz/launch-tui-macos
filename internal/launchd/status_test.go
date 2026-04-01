package launchd

import "testing"

func TestServiceStatusIsValid(t *testing.T) {
	valid := []ServiceStatus{
		StatusRunning,
		StatusLoaded,
		StatusStopped,
		StatusUnloaded,
		StatusError,
		StatusUnknown,
	}

	for _, s := range valid {
		if !s.IsValid() {
			t.Fatalf("expected %q to be valid", s)
		}
	}

	invalid := ServiceStatus("bogus")
	if invalid.IsValid() {
		t.Fatalf("expected %q to be invalid", invalid)
	}
}

func TestServiceStatusEmoji(t *testing.T) {
	cases := map[ServiceStatus]string{
		StatusRunning:  "🟢",
		StatusLoaded:   "🟡",
		StatusStopped:  "🟠",
		StatusUnloaded: "⚪",
		StatusError:    "🔴",
		StatusUnknown:  "❔",
	}

	for status, expected := range cases {
		if got := status.Emoji(); got != expected {
			t.Fatalf("emoji mismatch for %q: got %q want %q", status, got, expected)
		}
	}
}

func TestServiceHelpers(t *testing.T) {
	pid := 42
	s := Service{Status: StatusRunning, PID: &pid}
	if !s.IsRunning() || !s.IsLoaded() || !s.IsHealthy() {
		t.Fatal("running service should be running/loaded/healthy")
	}

	s = Service{Status: StatusLoaded}
	if s.IsRunning() || !s.IsLoaded() || !s.IsHealthy() {
		t.Fatal("loaded service should be loaded/healthy and not running")
	}

	s = Service{Status: StatusError}
	if s.IsHealthy() {
		t.Fatal("error service should not be healthy")
	}
}
