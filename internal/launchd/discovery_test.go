package launchd

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoveryFindsAgentsAndDaemons(t *testing.T) {
	temp := t.TempDir()
	agents := filepath.Join(temp, "Library", "LaunchAgents")
	daemons := filepath.Join(temp, "Library", "LaunchDaemons")
	mustMkdirAll(t, agents)
	mustMkdirAll(t, daemons)

	writePlist(t, filepath.Join(agents, "com.example.agent.plist"), "com.example.agent")
	writePlist(t, filepath.Join(daemons, "com.example.daemon.plist"), "com.example.daemon")

	services, err := DiscoverServices([]string{agents, daemons})
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}
	if len(services) != 2 {
		t.Fatalf("expected 2 services, got %d", len(services))
	}

	if services[0].Type != ServiceTypeAgent {
		t.Fatalf("expected first service type agent, got %q", services[0].Type)
	}
	if services[1].Type != ServiceTypeDaemon {
		t.Fatalf("expected second service type daemon, got %q", services[1].Type)
	}
}

func TestDiscoveryFallbacksToFilenameWhenNoLabel(t *testing.T) {
	temp := t.TempDir()
	agents := filepath.Join(temp, "Library", "LaunchAgents")
	mustMkdirAll(t, agents)

	path := filepath.Join(agents, "com.example.no-label.plist")
	if err := os.WriteFile(path, []byte("<plist><dict><key>ProgramArguments</key><array/></dict></plist>"), 0o644); err != nil {
		t.Fatal(err)
	}

	services, err := DiscoverServices([]string{agents})
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}
	if len(services) != 1 {
		t.Fatalf("expected 1 service, got %d", len(services))
	}
	if services[0].Label != "com.example.no-label" {
		t.Fatalf("expected fallback label from filename, got %q", services[0].Label)
	}
}

func TestDiscoveryPerformanceSmoke(t *testing.T) {
	temp := t.TempDir()
	agents := filepath.Join(temp, "Library", "LaunchAgents")
	mustMkdirAll(t, agents)

	const count = 500
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("com.example.agent.%03d.plist", i)
		label := fmt.Sprintf("com.example.agent.%03d", i)
		writePlist(t, filepath.Join(agents, name), label)
	}

	start := time.Now()
	services, err := DiscoverServices([]string{agents})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}
	if len(services) != count {
		t.Fatalf("expected %d services, got %d", count, len(services))
	}

	ms := elapsed.Milliseconds()
	t.Logf("Discovery performance: %d services in %d ms", len(services), ms)

	if elapsed > 500*time.Millisecond {
		t.Fatalf("discovery too slow: %d ms for %d services", ms, len(services))
	}
}

func BenchmarkDiscovery(b *testing.B) {
	temp := b.TempDir()
	agents := filepath.Join(temp, "Library", "LaunchAgents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		b.Fatal(err)
	}

	const count = 1000
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("com.example.agent.%04d.plist", i)
		label := fmt.Sprintf("com.example.agent.%04d", i)
		content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>Label</key><string>%s</string></dict></plist>`, label)
		if err := os.WriteFile(filepath.Join(agents, name), []byte(content), 0o644); err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		services, err := DiscoverServices([]string{agents})
		if err != nil {
			b.Fatal(err)
		}
		if len(services) != count {
			b.Fatalf("expected %d services, got %d", count, len(services))
		}
	}
}

func writePlist(t *testing.T, path, label string) {
	t.Helper()
	content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>%s</string>
</dict>
</plist>`, label)

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write plist: %v", err)
	}
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}
