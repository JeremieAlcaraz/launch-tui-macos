package launchd

import "context"

type DiscoverFunc func(paths []string) ([]Service, error)

type RuntimeStatusApplier interface {
	ApplyRuntimeStatus(ctx context.Context, services []Service) ([]Service, error)
}

type Catalog struct {
	paths    []string
	discover DiscoverFunc
	runtime  RuntimeStatusApplier
}

func NewCatalog(paths []string, runtime RuntimeStatusApplier) *Catalog {
	return &Catalog{
		paths:    paths,
		discover: DiscoverServices,
		runtime:  runtime,
	}
}

func NewSystemCatalog() (*Catalog, error) {
	paths, err := DefaultDiscoveryPaths()
	if err != nil {
		return nil, err
	}
	return NewCatalog(paths, NewLaunchctlAdapter()), nil
}

func (c *Catalog) ListServices(ctx context.Context) ([]Service, error) {
	services, err := c.discover(c.paths)
	if err != nil {
		return nil, err
	}
	if c.runtime == nil {
		return services, nil
	}
	return c.runtime.ApplyRuntimeStatus(ctx, services)
}

func (c *Catalog) Refresh(ctx context.Context) ([]Service, error) {
	return c.ListServices(ctx)
}
