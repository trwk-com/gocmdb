package nodes

import "context"

type (
	Conn interface {
		Context() context.Context
	}

	Tx interface {
		Conn
	}
)
