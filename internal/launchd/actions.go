package launchd

import (
	"context"
	"fmt"
	"os"
	"strings"
)

type ActionManager struct {
	runner launchctlRunner
}

func NewActionManager() ActionManager {
	return ActionManager{runner: execRunner{}}
}

func NewActionManagerWithRunner(r launchctlRunner) ActionManager {
	return ActionManager{runner: r}
}

func (a ActionManager) Load(ctx context.Context, service Service) error {
	domain := launchDomain(service)
	return a.run(ctx, "bootstrap", domain, service.PlistPath)
}

func (a ActionManager) Unload(ctx context.Context, service Service) error {
	domain := launchDomain(service)
	if service.PlistPath != "" {
		return a.run(ctx, "bootout", domain, service.PlistPath)
	}
	target := domain + "/" + service.Label
	return a.run(ctx, "bootout", target)
}

func (a ActionManager) Enable(ctx context.Context, service Service) error {
	domain := launchDomain(service)
	target := domain + "/" + service.Label
	return a.run(ctx, "enable", target)
}

func (a ActionManager) Disable(ctx context.Context, service Service) error {
	domain := launchDomain(service)
	target := domain + "/" + service.Label
	return a.run(ctx, "disable", target)
}

func (a ActionManager) Restart(ctx context.Context, service Service) error {
	if err := a.Unload(ctx, service); err != nil && !isNoSuchProcessError(err) {
		return err
	}
	return a.Load(ctx, service)
}

func launchDomain(service Service) string {
	if service.Type == ServiceTypeDaemon {
		return "system"
	}
	return fmt.Sprintf("gui/%d", os.Getuid())
}

func (a ActionManager) run(ctx context.Context, args ...string) error {
	out, err := a.runner.Run(ctx, "launchctl", args...)
	if err != nil {
		return fmt.Errorf("launchctl %s failed: %v - %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func isNoSuchProcessError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such process")
}
