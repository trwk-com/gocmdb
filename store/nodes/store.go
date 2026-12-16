package nodes

import "context"

type (
	Store interface {
		Ping(ctx context.Context) error
		Close(ctx context.Context) error

		Conn(ctx context.Context, cb func(conn Conn) error) error
		Tx(ctx context.Context, cb func(tx Tx) error) error
	}
)
