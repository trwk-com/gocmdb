package store

import (
	"github.com/trwk-com/gocmdb/store/nodes"
	"github.com/trwk-com/gocmdb/store/objects"
)

type (
	Store struct {
		nodes nodes.Store
		objs  objects.Store
	}
)

func New(nodes nodes.Store, objs objects.Store) Store {
	return Store{
		nodes: nodes,
		objs:  objs,
	}
}

func (s Store) Nodes() nodes.Store {
	return s.nodes
}

func (s Store) Objects() objects.Store {
	return s.objs
}
