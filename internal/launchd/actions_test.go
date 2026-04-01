package launchd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type recordRunner struct {
	calls [][]string
	errAt int
}

func (r *recordRunner) Run(_ context.Context, _ string, args ...string) ([]byte, error) {
	r.calls = append(r.calls, append([]string{}, args...))
	if r.errAt > 0 && len(r.calls) == r.errAt {
		return []byte("boom"), errors.New("boom")
	}
	return []byte("ok"), nil
}

func TestActionsLoadUnloadEnableDisable(t *testing.T) {
	r := &recordRunner{}
	actions := NewActionManagerWithRunner(r)
	service := Service{Label: "com.example.agent", PlistPath: "/tmp/com.example.agent.plist", Type: ServiceTypeAgent}
	domain := fmt.Sprintf("gui/%d", os.Getuid())

	if err := actions.Load(context.Background(), service); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if err := actions.Unload(context.Background(), service); err != nil {
		t.Fatalf("unload failed: %v", err)
	}
	if err := actions.Enable(context.Background(), service); err != nil {
		t.Fatalf("enable failed: %v", err)
	}
	if err := actions.Disable(context.Background(), service); err != nil {
		t.Fatalf("disable failed: %v", err)
	}

	want := [][]string{
		{"bootstrap", domain, "/tmp/com.example.agent.plist"},
		{"bootout", domain, "/tmp/com.example.agent.plist"},
		{"enable", domain + "/com.example.agent"},
		{"disable", domain + "/com.example.agent"},
	}
	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\n got=%v\nwant=%v", r.calls, want)
	}
}

func TestActionsRestart(t *testing.T) {
	r := &recordRunner{}
	actions := NewActionManagerWithRunner(r)
	service := Service{Label: "com.example.daemon", PlistPath: "/Library/LaunchDaemons/com.example.daemon.plist", Type: ServiceTypeDaemon}

	if err := actions.Restart(context.Background(), service); err != nil {
		t.Fatalf("restart failed: %v", err)
	}

	want := [][]string{
		{"bootout", "system", "/Library/LaunchDaemons/com.example.daemon.plist"},
		{"bootstrap", "system", "/Library/LaunchDaemons/com.example.daemon.plist"},
	}
	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\n got=%v\nwant=%v", r.calls, want)
	}
}

func TestActionsReturnsError(t *testing.T) {
	r := &recordRunner{errAt: 1}
	actions := NewActionManagerWithRunner(r)
	service := Service{Label: "com.example.agent", PlistPath: "/tmp/com.example.agent.plist", Type: ServiceTypeAgent}

	if err := actions.Load(context.Background(), service); err == nil {
		t.Fatal("expected error")
	}
}
