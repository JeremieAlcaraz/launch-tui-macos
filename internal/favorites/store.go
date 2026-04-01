package favorites

import "context"

type Store interface {
	GetAll(ctx context.Context) (map[string]bool, error)
	Set(ctx context.Context, label string, value bool) error
}
