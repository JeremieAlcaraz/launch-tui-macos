package launchd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var errLaunchctlUnavailable = errors.New("launchctl unavailable")

type launchctlRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type execRunner struct{}

func (r execRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

type LaunchctlAdapter struct {
	runner launchctlRunner
}

func NewLaunchctlAdapter() LaunchctlAdapter {
	return LaunchctlAdapter{runner: execRunner{}}
}

func NewLaunchctlAdapterWithRunner(r launchctlRunner) LaunchctlAdapter {
	return LaunchctlAdapter{runner: r}
}

func (a LaunchctlAdapter) ApplyRuntimeStatus(ctx context.Context, services []Service) ([]Service, error) {
	out, err := a.runner.Run(ctx, "launchctl", "list")
	if err != nil {
		return nil, fmt.Errorf("%w: %v - %s", errLaunchctlUnavailable, err, strings.TrimSpace(string(out)))
	}

	entries := parseLaunchctlListOutput(string(out))
	indexed := make(map[string]launchctlEntry, len(entries))
	for _, e := range entries {
		indexed[e.Label] = e
	}

	disabled := a.fetchDisabledMap(ctx)
	result := make([]Service, 0, len(services))
	for _, s := range services {
		next := s
		next.Disabled = disabled[s.Label]
		if e, ok := indexed[s.Label]; ok {
			next.PID = e.PID
			next.LastExit = e.LastExit
			switch {
			case e.PID != nil:
				next.Status = StatusRunning
			case e.LastExit != nil && *e.LastExit != 0:
				next.Status = StatusError
			default:
				next.Status = StatusLoaded
			}
		} else {
			next.PID = nil
			next.LastExit = nil
			next.Status = StatusUnloaded
		}
		result = append(result, next)
	}

	return result, nil
}

type launchctlEntry struct {
	PID      *int
	LastExit *int
	Label    string
}

func parseLaunchctlListOutput(raw string) []launchctlEntry {
	lines := strings.Split(raw, "\n")
	entries := make([]launchctlEntry, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "PID") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		label := fields[len(fields)-1]
		pid := parseLaunchctlInt(fields[0])
		status := parseLaunchctlInt(fields[1])

		entries = append(entries, launchctlEntry{
			PID:      pid,
			LastExit: status,
			Label:    label,
		})
	}

	return entries
}

func parseLaunchctlInt(raw string) *int {
	if raw == "-" {
		return nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil
	}
	return &v
}

func (a LaunchctlAdapter) fetchDisabledMap(ctx context.Context) map[string]bool {
	result := map[string]bool{}
	domains := []string{fmt.Sprintf("gui/%d", os.Getuid()), fmt.Sprintf("user/%d", os.Getuid())}
	for _, domain := range domains {
		out, err := a.runner.Run(ctx, "launchctl", "print-disabled", domain)
		if err != nil {
			continue
		}
		for label, disabled := range parsePrintDisabledOutput(string(out)) {
			if disabled {
				result[label] = true
			}
		}
	}
	return result
}

func parsePrintDisabledOutput(raw string) map[string]bool {
	out := map[string]bool{}
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "=>") {
			continue
		}
		parts := strings.SplitN(line, "=>", 2)
		if len(parts) != 2 {
			continue
		}
		label := strings.Trim(parts[0], "\t \"")
		state := strings.TrimSpace(parts[1])
		out[label] = strings.HasPrefix(state, "disabled")
	}
	return out
}
