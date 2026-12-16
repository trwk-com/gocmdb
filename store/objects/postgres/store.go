package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trwk-com/gocmdb/store/objects"
)

type (
	Store struct {
		pool *pgxpool.Pool
	}
)

func New(pool *pgxpool.Pool) Store {
	return Store{pool: pool}
}

func (s Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s Store) Close(ctx context.Context) error {
	s.pool.Close()
	return nil
}

var (
	_ objects.Store = Store{}
)
