package app

import (
	"testing"
	"time"

	"github.com/ignacio/mquery/internal/domain"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestDetectColumns(t *testing.T) {
	tests := []struct {
		name     string
		docs     []bson.M
		expected []string
	}{
		{
			name:     "empty documents",
			docs:     []bson.M{},
			expected: []string{"_id"},
		},
		{
			name: "single document",
			docs: []bson.M{
				{"_id": primitive.NewObjectID(), "name": "alice", "age": 30},
			},
			expected: []string{"_id", "age", "name"},
		},
		{
			name: "multiple documents with overlapping fields",
			docs: []bson.M{
				{"_id": primitive.NewObjectID(), "name": "alice", "age": 30},
				{"_id": primitive.NewObjectID(), "name": "bob", "email": "bob@example.com"},
			},
			expected: []string{"_id", "age", "name", "email"},
		},
		{
			name: "fields sorted alphabetically",
			docs: []bson.M{
				{"_id": primitive.NewObjectID(), "zebra": 1, "apple": 2, "banana": 3},
			},
			expected: []string{"_id", "apple", "banana", "zebra"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detectColumns(tt.docs)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatValue(t *testing.T) {
	oid := primitive.NewObjectID()
	now := primitive.NewDateTimeFromTime(time.Date(2024, 2, 9, 12, 34, 56, 0, time.UTC))

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "ObjectID",
			input:    oid,
			expected: oid.Hex(),
		},
		{
			name:     "DateTime",
			input:    now,
			expected: now.Time().Format("2006-01-02T15:04:05Z07:00"),
		},
		{
			name:     "nil",
			input:    nil,
			expected: "null",
		},
		{
			name:     "boolean true",
			input:    true,
			expected: "true",
		},
		{
			name:     "boolean false",
			input:    false,
			expected: "false",
		},
		{
			name:     "short string",
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "long string truncated",
			input:    "this is a very long string that should be truncated because it exceeds the limit",
			expected: "this is a very long string that should be trunc...",
		},
		{
			name:     "array",
			input:    primitive.A{"a", "b", "c"},
			expected: `["a","b","c"]`,
		},
		{
			name:     "object",
			input:    primitive.M{"key": "value"},
			expected: "map[key:value]",
		},
		{
			name:     "integer",
			input:    42,
			expected: "42",
		},
		{
			name:     "float",
			input:    3.14,
			expected: "3.14",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatValue(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatValueLongStrings(t *testing.T) {
	longStr := "this is a very long string that exceeds fifty characters total"
	result := formatValue(longStr)

	assert.Equal(t, "this is a very long string that exceeds fifty c...", result)
	assert.LessOrEqual(t, len(result), 50)
}

func TestFormatValueLongJSON(t *testing.T) {
	arr := primitive.A{
		"a", "b", "c", "d", "e", "f", "g", "h", "i", "j",
		"k", "l", "m", "n", "o", "p", "q", "r", "s", "t",
	}
	result := formatValue(arr)
	assert.LessOrEqual(t, len(result), 50)
	assert.Contains(t, result, "...")
}

func TestNewResultsModel(t *testing.T) {
	docs := []bson.M{
		{
			"_id":  primitive.NewObjectID(),
			"name": "alice",
			"age":  30,
		},
		{
			"_id":   primitive.NewObjectID(),
			"name":  "bob",
			"email": "bob@example.com",
		},
	}

	results := domain.QueryResults{
		Docs:     docs,
		Total:    100,
		Page:     0,
		PageSize: 50,
		Elapsed:  123 * time.Millisecond,
	}

	filter := bson.D{
		{Key: "age", Value: bson.M{"$gt": 25}},
	}

	rm := newResultsModel(results, filter, 120, 40, nil)

	assert.Equal(t, int64(100), rm.total)
	assert.Equal(t, 0, rm.page)
	assert.Equal(t, 50, rm.pageSize)
	assert.Equal(t, 123*time.Millisecond, rm.elapsed)
	assert.Equal(t, 2, len(rm.docs))
	assert.Greater(t, len(rm.columns), 0)
	assert.Equal(t, "_id", rm.columns[0])
}

func TestFilterToJSON(t *testing.T) {
	tests := []struct {
		name    string
		filter  bson.D
		hasKeys []string
	}{
		{
			name:   "empty filter",
			filter: bson.D{},
		},
		{
			name: "simple equals",
			filter: bson.D{
				{Key: "status", Value: "active"},
			},
			hasKeys: []string{"status"},
		},
		{
			name: "comparison operator",
			filter: bson.D{
				{Key: "age", Value: bson.M{"$gt": 25}},
			},
			hasKeys: []string{"age", "$gt"},
		},
		{
			name: "multiple conditions",
			filter: bson.D{
				{Key: "status", Value: "active"},
				{Key: "age", Value: bson.M{"$gte": 18}},
			},
			hasKeys: []string{"status", "age", "$gte"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterToJSON(tt.filter)
			assert.NotEmpty(t, result)
			for _, key := range tt.hasKeys {
				assert.Contains(t, result, key)
			}
		})
	}
}
