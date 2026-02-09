package app

import (
	"context"
	"testing"

	"github.com/ignacio/mquery/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

type stubConnector struct {
	store Store
	err   error
}

func (s stubConnector) Connect(ctx context.Context, uri string) (Store, error) {
	return s.store, s.err
}

type stubStore struct{}

func (stubStore) ListDatabases(ctx context.Context) ([]string, error) {
	return nil, nil
}

func (stubStore) ListCollections(ctx context.Context, db string) ([]string, error) {
	return nil, nil
}

func (stubStore) ListIndexes(ctx context.Context, db, coll string) ([]domain.IndexMeta, error) {
	return nil, nil
}

func (stubStore) DistinctValues(ctx context.Context, db, coll string, idx domain.IndexMeta) ([]domain.FieldDistinct, error) {
	return nil, nil
}

func (stubStore) Query(ctx context.Context, db, coll string, filter bson.D, idx domain.IndexMeta, page, pageSize int) (domain.QueryResults, error) {
	return domain.QueryResults{}, nil
}

func TestNewModel_NoStore_StartsAtConnect(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})

	assert.Equal(t, screenConnect, m.screen)
	assert.NotNil(t, m.form)
	assert.Equal(t, "", m.formURI)
}

func TestNewModel_WithStore_StartsAtLoading(t *testing.T) {
	m := NewModel(stubConnector{}, stubStore{}, "mongodb://example", Config{})

	assert.Equal(t, screenLoading, m.screen)
	assert.Equal(t, "mongodb://example", m.uri)
}

func TestOnFormComplete_Connect_DefaultsURI(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenConnect
	m.formURI = ""

	model, _ := m.onFormComplete()
	updated, ok := model.(*Model)
	require.True(t, ok)

	assert.Equal(t, "mongodb://localhost:27017", updated.uri)
	assert.Equal(t, screenLoading, updated.screen)
}

func TestOnFormComplete_SelectDB_SetsDB(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenSelectDB
	m.formDB = "db1"

	model, _ := m.onFormComplete()
	updated, ok := model.(*Model)
	require.True(t, ok)

	assert.Equal(t, "db1", updated.db)
	assert.Equal(t, screenLoading, updated.screen)
}

func TestOnFormComplete_SelectCollection_SetsCollection(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenSelectCollection
	m.formCollection = "users"

	model, _ := m.onFormComplete()
	updated, ok := model.(*Model)
	require.True(t, ok)

	assert.Equal(t, "users", updated.collection)
	assert.Equal(t, screenLoading, updated.screen)
}

func TestOnFormComplete_SelectIndex_SetsIndexInfo(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenSelectIndex

	idx1 := domain.IndexMeta{Name: "_id_", Keys: bson.D{{Key: "_id", Value: int32(1)}}}
	idx2 := domain.IndexMeta{Name: "status_country", Keys: bson.D{{Key: "status", Value: int32(1)}, {Key: "country", Value: int32(1)}}}
	m.indexes = []domain.IndexMeta{idx1, idx2}
	m.formIndex = "status_country"

	model, _ := m.onFormComplete()
	updated, ok := model.(*Model)
	require.True(t, ok)

	require.NotNil(t, updated.indexInfo)
	assert.Equal(t, "status_country", updated.indexInfo.Name)
	assert.Equal(t, screenLoading, updated.screen)
}

func TestOnFormComplete_BuildQuery_BuildsFilter(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenBuildQuery

	idx := domain.IndexMeta{Name: "status_age", Keys: bson.D{{Key: "status", Value: int32(1)}, {Key: "age", Value: int32(1)}}}
	m.indexInfo = &idx
	m.operators = []string{"=", ">="}
	m.values = []string{"active", "21"}

	model, _ := m.onFormComplete()
	updated, ok := model.(*Model)
	require.True(t, ok)

	expected := bson.D{
		{Key: "status", Value: "active"},
		{Key: "age", Value: bson.M{"$gte": int64(21)}},
	}
	assert.Equal(t, expected, updated.filter)
	assert.Equal(t, screenLoading, updated.screen)
}

func TestGoBack_FromError_ReturnsToConnect(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenError
	m.uri = "mongodb://example"
	m.errMsg = "boom"

	model, _ := m.goBack()
	updated, ok := model.(*Model)
	require.True(t, ok)

	assert.Equal(t, screenConnect, updated.screen)
	assert.Equal(t, "mongodb://example", updated.formURI)
	assert.NotNil(t, updated.form)
	assert.Equal(t, "", updated.errMsg)
}

func TestGoBack_FromSelectCollection_ResetsCollection(t *testing.T) {
	m := NewModel(stubConnector{}, nil, "", Config{})
	m.screen = screenSelectCollection
	m.collection = "users"

	model, _ := m.goBack()
	updated, ok := model.(*Model)
	require.True(t, ok)

	assert.Equal(t, screenLoading, updated.screen)
	assert.Equal(t, "", updated.collection)
}
