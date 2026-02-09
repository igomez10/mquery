package app

import (
	"context"

	"github.com/ignacio/mquery/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type Connector interface {
	Connect(ctx context.Context, uri string) (Store, error)
}

type Store interface {
	ListDatabases(ctx context.Context) ([]string, error)
	ListCollections(ctx context.Context, db string) ([]string, error)
	ListIndexes(ctx context.Context, db, coll string) ([]domain.IndexMeta, error)
	DistinctValues(ctx context.Context, db, coll string, idx domain.IndexMeta) ([]domain.FieldDistinct, error)
	Query(ctx context.Context, db, coll string, filter bson.D, idx domain.IndexMeta, page, pageSize int) (domain.QueryResults, error)
}
