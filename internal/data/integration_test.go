package data

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ignacio/mquery/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func startMongoContainer(ctx context.Context, t *testing.T) (testcontainers.Container, string) {
	req := testcontainers.ContainerRequest{
		Image:        "mongo:7.0",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForLog("Waiting for connections"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err, "should start mongo container")

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "27017")
	require.NoError(t, err)

	uri := "mongodb://" + host + ":" + port.Port()
	return container, uri
}

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
}

func setupTestDB(ctx context.Context, t *testing.T, client *mongo.Client) {
	db := client.Database("test_db")

	_ = db.Collection("users").Drop(ctx)
	_ = db.Collection("orders").Drop(ctx)

	usersCollection := db.Collection("users")
	users := []interface{}{
		bson.M{
			"name":      "alice",
			"email":     "alice@example.com",
			"age":       30,
			"status":    "active",
			"country":   "US",
			"createdAt": time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		},
		bson.M{
			"name":      "bob",
			"email":     "bob@example.com",
			"age":       25,
			"status":    "active",
			"country":   "UK",
			"createdAt": time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
		},
		bson.M{
			"name":      "charlie",
			"email":     "charlie@example.com",
			"age":       35,
			"status":    "inactive",
			"country":   "DE",
			"createdAt": time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	_, err := usersCollection.InsertMany(ctx, users)
	require.NoError(t, err)

	_, err = usersCollection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "country", Value: 1}},
			Options: options.Index().SetName("status_country"),
		},
	)
	require.NoError(t, err)

	_, err = usersCollection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetName("email_unique").SetUnique(true),
		},
	)
	require.NoError(t, err)

	ordersCollection := db.Collection("orders")
	orders := []interface{}{
		bson.M{
			"userId":    "user_1",
			"product":   "widget",
			"status":    "pending",
			"quantity":  5,
			"amount":    99.99,
			"orderedAt": time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
		bson.M{
			"userId":    "user_2",
			"product":   "gadget",
			"status":    "shipped",
			"quantity":  3,
			"amount":    149.99,
			"orderedAt": time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
		},
		bson.M{
			"userId":    "user_1",
			"product":   "widget",
			"status":    "delivered",
			"quantity":  1,
			"amount":    99.99,
			"orderedAt": time.Date(2024, 2, 5, 0, 0, 0, 0, time.UTC),
		},
	}

	_, err = ordersCollection.InsertMany(ctx, orders)
	require.NoError(t, err)

	_, err = ordersCollection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "orderedAt", Value: -1}},
			Options: options.Index().SetName("status_date"),
		},
	)
	require.NoError(t, err)
}

func TestConnect(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	connector := MongoConnector{}
	store, err := connector.Connect(ctx, uri)
	require.NoError(t, err)
	require.NotNil(t, store)
}

func TestListDatabases(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	dbs, err := store.ListDatabases(ctx)
	require.NoError(t, err)
	assert.Contains(t, dbs, "test_db")
}

func TestListCollections(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	cols, err := store.ListCollections(ctx, "test_db")
	require.NoError(t, err)
	assert.Contains(t, cols, "users")
	assert.Contains(t, cols, "orders")
}

func TestListIndexes(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	indexes, err := store.ListIndexes(ctx, "test_db", "users")
	require.NoError(t, err)
	assert.Greater(t, len(indexes), 1)

	indexNames := make(map[string]bool)
	for _, idx := range indexes {
		indexNames[idx.Name] = true
	}
	assert.True(t, indexNames["_id_"])
	assert.True(t, indexNames["status_country"])
	assert.True(t, indexNames["email_unique"])

	for _, idx := range indexes {
		if idx.Name == "email_unique" {
			assert.True(t, idx.Unique)
		}
	}
}

func TestDistinctValues(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	indexes, err := store.ListIndexes(ctx, "test_db", "users")
	require.NoError(t, err)

	var statusCountryIndex domain.IndexMeta
	for _, idx := range indexes {
		if idx.Name == "status_country" {
			statusCountryIndex = idx
			break
		}
	}
	require.NotEmpty(t, statusCountryIndex.Name)

	fields, err := store.DistinctValues(ctx, "test_db", "users", statusCountryIndex)
	require.NoError(t, err)
	assert.Equal(t, 2, len(fields))

	for _, field := range fields {
		if field.FieldName == "status" || field.FieldName == "country" {
			assert.True(t, field.LowCard, "should be marked as low cardinality")
			assert.Greater(t, len(field.Values), 0)
		}
	}
}

func TestDistinctValuesHighCardinality(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	db := client.Database("test_db")
	collection := db.Collection("items")
	_ = collection.Drop(ctx)

	docs := make([]interface{}, 0, 150)
	for i := 0; i < 150; i++ {
		docs = append(docs, bson.M{"tag": fmt.Sprintf("tag_%03d", i)})
	}
	_, err = collection.InsertMany(ctx, docs)
	require.NoError(t, err)

	_, err = collection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "tag", Value: 1}},
			Options: options.Index().SetName("tag_idx"),
		},
	)
	require.NoError(t, err)

	store := &MongoStore{client: client}
	indexes, err := store.ListIndexes(ctx, "test_db", "items")
	require.NoError(t, err)

	var tagIndex domain.IndexMeta
	for _, idx := range indexes {
		if idx.Name == "tag_idx" {
			tagIndex = idx
			break
		}
	}
	require.NotEmpty(t, tagIndex.Name)

	fields, err := store.DistinctValues(ctx, "test_db", "items", tagIndex)
	require.NoError(t, err)
	require.Len(t, fields, 1)
	field := fields[0]
	assert.Equal(t, "tag", field.FieldName)
	assert.False(t, field.LowCard)
	assert.Len(t, field.Values, 0)
}

func TestQuery(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	indexes, err := store.ListIndexes(ctx, "test_db", "users")
	require.NoError(t, err)

	var statusCountryIndex domain.IndexMeta
	for _, idx := range indexes {
		if idx.Name == "status_country" {
			statusCountryIndex = idx
			break
		}
	}

	filter := bson.D{
		{Key: "status", Value: "active"},
	}

	results, err := store.Query(ctx, "test_db", "users", filter, statusCountryIndex, 0, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), results.Total)
	assert.Equal(t, 2, len(results.Docs))

	for _, doc := range results.Docs {
		assert.Equal(t, "active", doc["status"])
	}
}

func TestQueryPagination(t *testing.T) {
	skipIfShort(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	container, uri := startMongoContainer(ctx, t)
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	setupTestDB(ctx, t, client)
	store := &MongoStore{client: client}

	indexes, err := store.ListIndexes(ctx, "test_db", "users")
	require.NoError(t, err)

	var idIndex domain.IndexMeta
	for _, idx := range indexes {
		if idx.Name == "_id_" {
			idIndex = idx
			break
		}
	}

	filter := bson.D{}

	results0, err := store.Query(ctx, "test_db", "users", filter, idIndex, 0, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, len(results0.Docs))
	assert.Equal(t, int64(3), results0.Total)

	results1, err := store.Query(ctx, "test_db", "users", filter, idIndex, 1, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, len(results1.Docs))
	assert.Equal(t, int64(3), results1.Total)

	doc0ID := results0.Docs[0]["_id"]
	doc1ID := results1.Docs[0]["_id"]
	assert.NotEqual(t, doc0ID, doc1ID)
}
