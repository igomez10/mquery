package app

import (
	"encoding/hex"
	"testing"

	"github.com/ignacio/mquery/internal/domain"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestInferTypedValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "boolean true",
			input:    "true",
			expected: true,
		},
		{
			name:     "boolean false",
			input:    "false",
			expected: false,
		},
		{
			name:     "boolean TRUE",
			input:    "TRUE",
			expected: true,
		},
		{
			name:     "null",
			input:    "null",
			expected: nil,
		},
		{
			name:     "integer positive",
			input:    "42",
			expected: int64(42),
		},
		{
			name:     "integer negative",
			input:    "-100",
			expected: int64(-100),
		},
		{
			name:     "float",
			input:    "3.14",
			expected: 3.14,
		},
		{
			name:     "float negative",
			input:    "-2.5",
			expected: -2.5,
		},
		{
			name:     "string fallback",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "ObjectID valid 24-char hex",
			input:    "507f1f77bcf86cd799439011",
			expected: primitive.ObjectID{0x50, 0x7f, 0x1f, 0x77, 0xbc, 0xf8, 0x6c, 0xd7, 0x99, 0x43, 0x90, 0x11},
		},
		{
			name:     "invalid ObjectID (too short)",
			input:    "507f1f77bcf86cd7994390",
			expected: "507f1f77bcf86cd7994390",
		},
		{
			name:     "invalid ObjectID (non-hex)",
			input:    "507f1f77bcf86cd799439g11",
			expected: "507f1f77bcf86cd799439g11",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := inferTypedValue(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildBSONFilter(t *testing.T) {
	tests := []struct {
		name       string
		conditions []domain.QueryCondition
		expected   bson.D
	}{
		{
			name:       "empty conditions",
			conditions: []domain.QueryCondition{},
			expected:   bson.D{},
		},
		{
			name: "skip operator",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "(skip)", Value: "active"},
			},
			expected: bson.D{},
		},
		{
			name: "empty value skipped",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "=", Value: ""},
			},
			expected: bson.D{},
		},
		{
			name: "any value skipped",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "=", Value: "(any)"},
			},
			expected: bson.D{},
		},
		{
			name: "equals operator with string",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "=", Value: "active"},
			},
			expected: bson.D{
				{Key: "status", Value: "active"},
			},
		},
		{
			name: "equals operator with int",
			conditions: []domain.QueryCondition{
				{Field: "age", Operator: "=", Value: "42"},
			},
			expected: bson.D{
				{Key: "age", Value: int64(42)},
			},
		},
		{
			name: "not equals operator",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "!=", Value: "banned"},
			},
			expected: bson.D{
				{Key: "status", Value: bson.M{"$ne": "banned"}},
			},
		},
		{
			name: "greater than operator",
			conditions: []domain.QueryCondition{
				{Field: "age", Operator: ">", Value: "30"},
			},
			expected: bson.D{
				{Key: "age", Value: bson.M{"$gt": int64(30)}},
			},
		},
		{
			name: "less than operator",
			conditions: []domain.QueryCondition{
				{Field: "score", Operator: "<", Value: "50.5"},
			},
			expected: bson.D{
				{Key: "score", Value: bson.M{"$lt": 50.5}},
			},
		},
		{
			name: "regex operator",
			conditions: []domain.QueryCondition{
				{Field: "email", Operator: "regex", Value: ".*@example.com"},
			},
			expected: bson.D{
				{Key: "email", Value: bson.M{"$regex": ".*@example.com"}},
			},
		},
		{
			name: "exists true",
			conditions: []domain.QueryCondition{
				{Field: "metadata", Operator: "exists", Value: "true"},
			},
			expected: bson.D{
				{Key: "metadata", Value: bson.M{"$exists": true}},
			},
		},
		{
			name: "exists false",
			conditions: []domain.QueryCondition{
				{Field: "metadata", Operator: "exists", Value: "false"},
			},
			expected: bson.D{
				{Key: "metadata", Value: bson.M{"$exists": false}},
			},
		},
		{
			name: "multiple conditions",
			conditions: []domain.QueryCondition{
				{Field: "status", Operator: "=", Value: "active"},
				{Field: "age", Operator: ">", Value: "25"},
				{Field: "role", Operator: "!=", Value: "guest"},
			},
			expected: bson.D{
				{Key: "status", Value: "active"},
				{Key: "age", Value: bson.M{"$gt": int64(25)}},
				{Key: "role", Value: bson.M{"$ne": "guest"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildBSONFilter(tt.conditions)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInferTypedValueWithObjectID(t *testing.T) {
	oid := primitive.NewObjectID()
	hexStr := hex.EncodeToString(oid[:])

	result := inferTypedValue(hexStr)
	parsedOID, ok := result.(primitive.ObjectID)
	assert.True(t, ok, "should return ObjectID type")
	assert.Equal(t, oid, parsedOID)
}

func TestBuildBSONFilterWithTypedValues(t *testing.T) {
	oid := primitive.NewObjectID()

	conditions := []domain.QueryCondition{
		{Field: "_id", Operator: "=", Value: oid.Hex()},
		{Field: "count", Operator: ">=", Value: "100"},
		{Field: "active", Operator: "=", Value: "true"},
	}

	filter := buildBSONFilter(conditions)

	assert.Equal(t, 3, len(filter))
	assert.Equal(t, "_id", filter[0].Key)
	assert.Equal(t, oid, filter[0].Value.(primitive.ObjectID))

	assert.Equal(t, "count", filter[1].Key)
	countCond := filter[1].Value.(bson.M)
	assert.Equal(t, int64(100), countCond["$gte"])

	assert.Equal(t, "active", filter[2].Key)
	assert.Equal(t, true, filter[2].Value)
}
