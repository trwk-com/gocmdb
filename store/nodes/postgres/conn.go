package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trwk-com/gocmdb/store/nodes"
)

type (
	Conn struct {
		ctx  context.Context
		conn *pgxpool.Conn
	}

	Tx struct {
		ctx context.Context
		tx  pgx.Tx
	}
)

func (s Store) Conn(ctx context.Context, cb func(conn nodes.Conn) error) error {
	return s.pool.AcquireFunc(ctx, func(conn *pgxpool.Conn) error {
		return cb(Conn{
			ctx:  ctx,
			conn: conn,
		})
	})
}

func (s Store) Tx(ctx context.Context, cb func(tx nodes.Tx) error) error {
	t, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer t.Rollback(ctx)

	if err := cb(Tx{ctx: ctx, tx: t}); err != nil {
		return err
	}

	return t.Commit(ctx)
}

func (c Conn) Context() context.Context {
	return c.ctx
}

func (t Tx) Context() context.Context {
	return t.ctx
}

var (
	_ nodes.Conn = Conn{}
	_ nodes.Tx   = Tx{}
)
