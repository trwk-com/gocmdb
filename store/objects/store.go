package objects

import "context"

type (
	Store interface {
		Ping(ctx context.Context) error
		Close(ctx context.Context) error
	}
)
