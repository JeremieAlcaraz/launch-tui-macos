package launchd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLogPaths(t *testing.T) {
	dir := t.TempDir()
	plist := filepath.Join(dir, "test.plist")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>StandardOutPath</key><string>/tmp/a.log</string>
<key>StandardErrorPath</key><string>/tmp/b.log</string>
</dict></plist>`
	if err := os.WriteFile(plist, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	paths, err := ReadLogPaths(plist)
	if err != nil {
		t.Fatalf("ReadLogPaths failed: %v", err)
	}
	if paths.Stdout != "/tmp/a.log" || paths.Stderr != "/tmp/b.log" {
		t.Fatalf("unexpected log paths: %#v", paths)
	}
}

func TestTailLines(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "x.log")
	if err := os.WriteFile(log, []byte("1\n2\n3\n4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lines, err := TailLines(log, 2)
	if err != nil {
		t.Fatalf("TailLines failed: %v", err)
	}
	if len(lines) != 2 || lines[0] != "3" || lines[1] != "4" {
		t.Fatalf("unexpected lines: %#v", lines)
	}
}
