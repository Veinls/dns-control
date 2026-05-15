package dns

import "context"

type Service interface {
	List(ctx context.Context) ([]string, error)
	Add(ctx context.Context, server string) error
	Remove(ctx context.Context, server string) error
}
