package data

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ignacio/mquery/internal/app"
	"github.com/ignacio/mquery/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoConnector struct{}

func (MongoConnector) Connect(ctx context.Context, uri string) (app.Store, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &MongoStore{client: client}, nil
}

type MongoStore struct {
	client *mongo.Client
}

func (m *MongoStore) ListDatabases(ctx context.Context) ([]string, error) {
	dbs, err := m.client.ListDatabaseNames(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	return dbs, nil
}

func (m *MongoStore) ListCollections(ctx context.Context, db string) ([]string, error) {
	colls, err := m.client.Database(db).ListCollectionNames(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	return colls, nil
}

func (m *MongoStore) ListIndexes(ctx context.Context, db, coll string) ([]domain.IndexMeta, error) {
	cur, err := m.client.Database(db).Collection(coll).Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var indexes []domain.IndexMeta
	for cur.Next(ctx) {
		idx := parseIndex(cur.Current)
		indexes = append(indexes, idx)
	}

	if err := cur.Err(); err != nil {
		return nil, err
	}

	return indexes, nil
}

func (m *MongoStore) DistinctValues(ctx context.Context, db, coll string, idx domain.IndexMeta) ([]domain.FieldDistinct, error) {
	collection := m.client.Database(db).Collection(coll)
	var fields []domain.FieldDistinct

	for _, key := range idx.Keys {
		fd := domain.FieldDistinct{FieldName: key.Key}

		distinctCtx, distinctCancel := context.WithTimeout(ctx, 5*time.Second)
		vals, err := collection.Distinct(distinctCtx, key.Key, bson.M{})
		distinctCancel()

		if err != nil {
			fd.LowCard = false
			fields = append(fields, fd)
			continue
		}

		if len(vals) < 100 {
			fd.LowCard = true
			strVals := make([]string, 0, len(vals))
			for _, v := range vals {
				strVals = append(strVals, formatDistinctValue(v))
			}
			sort.Strings(strVals)
			fd.Values = strVals
		}

		fields = append(fields, fd)
	}

	return fields, nil
}

func (m *MongoStore) Query(ctx context.Context, db, coll string, filter bson.D, idx domain.IndexMeta, page, pageSize int) (domain.QueryResults, error) {
	collection := m.client.Database(db).Collection(coll)

	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return domain.QueryResults{}, err
	}

	skip := int64(page * pageSize)
	limit := int64(pageSize)
	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetHint(idx.Keys)

	cur, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return domain.QueryResults{}, err
	}
	defer cur.Close(ctx)

	var docs []bson.M
	if err := cur.All(ctx, &docs); err != nil {
		return domain.QueryResults{}, err
	}

	return domain.QueryResults{
		Docs:  docs,
		Total: total,
	}, nil
}

func parseIndex(raw bson.Raw) domain.IndexMeta {
	var doc struct {
		Name   string `bson:"name"`
		Key    bson.D `bson:"key"`
		Unique bool   `bson:"unique"`
	}
	_ = bson.Unmarshal(raw, &doc)

	var parts []string
	for _, e := range doc.Key {
		dir := "asc"
		switch v := e.Value.(type) {
		case int32:
			if v < 0 {
				dir = "desc"
			}
		case int64:
			if v < 0 {
				dir = "desc"
			}
		case float64:
			if v < 0 {
				dir = "desc"
			}
		case string:
			dir = v
		}
		parts = append(parts, fmt.Sprintf("%s (%s)", e.Key, dir))
	}

	label := fmt.Sprintf("%s: %s", doc.Name, strings.Join(parts, ", "))
	if doc.Unique {
		label += " [unique]"
	}

	return domain.IndexMeta{
		Name:   doc.Name,
		Keys:   doc.Key,
		Unique: doc.Unique,
		Label:  label,
	}
}

func formatDistinctValue(v interface{}) string {
	switch val := v.(type) {
	case primitive.ObjectID:
		return val.Hex()
	case string:
		return val
	case nil:
		return "null"
	case bool:
		if val {
			return "true"
		}
		return "false"
	case primitive.DateTime:
		return val.Time().Format(time.RFC3339)
	default:
		return fmt.Sprintf("%v", val)
	}
}
