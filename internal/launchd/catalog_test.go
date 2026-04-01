package launchd

import (
	"context"
	"errors"
	"testing"
)

type fakeRuntimeAdapter struct {
	called   bool
	returned []Service
	err      error
}

func (f *fakeRuntimeAdapter) ApplyRuntimeStatus(_ context.Context, services []Service) ([]Service, error) {
	f.called = true
	if f.err != nil {
		return nil, f.err
	}
	if f.returned != nil {
		return f.returned, nil
	}
	return services, nil
}

func TestCatalogListServicesUsesDiscoveryAndRuntime(t *testing.T) {
	runtime := &fakeRuntimeAdapter{returned: []Service{{Label: "com.example.a", Status: StatusRunning}}}
	catalog := NewCatalog([]string{"/tmp/a"}, runtime)
	catalog.discover = func(paths []string) ([]Service, error) {
		if len(paths) != 1 || paths[0] != "/tmp/a" {
			t.Fatalf("unexpected paths: %#v", paths)
		}
		return []Service{{Label: "com.example.a", Status: StatusUnknown}}, nil
	}

	services, err := catalog.ListServices(context.Background())
	if err != nil {
		t.Fatalf("list services failed: %v", err)
	}
	if !runtime.called {
		t.Fatal("expected runtime adapter to be called")
	}
	if len(services) != 1 || services[0].Status != StatusRunning {
		t.Fatalf("unexpected services: %#v", services)
	}
}

func TestCatalogListServicesDiscoveryError(t *testing.T) {
	runtime := &fakeRuntimeAdapter{}
	catalog := NewCatalog(nil, runtime)
	catalog.discover = func(_ []string) ([]Service, error) {
		return nil, errors.New("discovery failed")
	}

	_, err := catalog.ListServices(context.Background())
	if err == nil {
		t.Fatal("expected discovery error")
	}
	if runtime.called {
		t.Fatal("runtime adapter should not be called when discovery fails")
	}
}

func TestCatalogListServicesRuntimeError(t *testing.T) {
	runtime := &fakeRuntimeAdapter{err: errors.New("runtime failed")}
	catalog := NewCatalog(nil, runtime)
	catalog.discover = func(_ []string) ([]Service, error) {
		return []Service{{Label: "x", Status: StatusUnknown}}, nil
	}

	_, err := catalog.ListServices(context.Background())
	if err == nil {
		t.Fatal("expected runtime error")
	}
}

func TestCatalogRefreshDelegatesToListServices(t *testing.T) {
	runtime := &fakeRuntimeAdapter{returned: []Service{{Label: "com.example.refresh", Status: StatusLoaded}}}
	catalog := NewCatalog(nil, runtime)
	catalog.discover = func(_ []string) ([]Service, error) {
		return []Service{{Label: "com.example.refresh", Status: StatusUnknown}}, nil
	}

	services, err := catalog.Refresh(context.Background())
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if len(services) != 1 || services[0].Status != StatusLoaded {
		t.Fatalf("unexpected refresh result: %#v", services)
	}
}
