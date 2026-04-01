package launchd

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeRunner struct {
	output []byte
	err    error
}

func (f fakeRunner) Run(_ context.Context, _ string, _ ...string) ([]byte, error) {
	return f.output, f.err
}

func TestLaunchctlApplyRuntimeStatus(t *testing.T) {
	output := "PID\tStatus\tLabel\n" +
		"123\t0\tcom.example.running\n" +
		"-\t0\tcom.example.loaded\n" +
		"-\t78\tcom.example.failed\n"
	adapter := NewLaunchctlAdapterWithRunner(fakeRunner{output: []byte(output)})

	services := []Service{
		{Label: "com.example.running", Status: StatusUnknown},
		{Label: "com.example.loaded", Status: StatusUnknown},
		{Label: "com.example.failed", Status: StatusUnknown},
		{Label: "com.example.unloaded", Status: StatusUnknown},
	}

	got, err := adapter.ApplyRuntimeStatus(context.Background(), services)
	if err != nil {
		t.Fatalf("apply runtime status failed: %v", err)
	}

	if got[0].Status != StatusRunning || got[0].PID == nil || *got[0].PID != 123 {
		t.Fatalf("running service mismatch: %+v", got[0])
	}
	if got[1].Status != StatusLoaded || got[1].PID != nil {
		t.Fatalf("loaded service mismatch: %+v", got[1])
	}
	if got[2].Status != StatusError || got[2].LastExit == nil || *got[2].LastExit != 78 {
		t.Fatalf("failed service mismatch: %+v", got[2])
	}
	if got[3].Status != StatusUnloaded {
		t.Fatalf("unloaded service mismatch: %+v", got[3])
	}
}

func TestLaunchctlApplyRuntimeStatusPropagatesError(t *testing.T) {
	adapter := NewLaunchctlAdapterWithRunner(fakeRunner{err: errors.New("boom")})
	_, err := adapter.ApplyRuntimeStatus(context.Background(), []Service{{Label: "x"}})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "launchctl unavailable") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseLaunchctlListOutput(t *testing.T) {
	entries := parseLaunchctlListOutput(`PID Status Label
321 0 com.test.one
- - com.test.two
invalid line
`)
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].PID == nil || *entries[0].PID != 321 {
		t.Fatalf("unexpected first pid: %+v", entries[0].PID)
	}
	if entries[1].PID != nil || entries[1].LastExit != nil {
		t.Fatalf("unexpected second entry values: %+v", entries[1])
	}
}

func TestParsePrintDisabledOutput(t *testing.T) {
	m := parsePrintDisabledOutput(`disabled services = {
		"com.test.disabled" => disabled
		"com.test.enabled" => enabled
	}`)
	if !m["com.test.disabled"] {
		t.Fatalf("expected com.test.disabled to be true")
	}
	if m["com.test.enabled"] {
		t.Fatalf("expected com.test.enabled to be false")
	}
}
