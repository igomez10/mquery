package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestFormatDistinctValue(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "string value",
			input:    "active",
			expected: "active",
		},
		{
			name:     "nil value",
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
			name:     "ObjectID",
			input:    primitive.ObjectID{0x50, 0x7f, 0x1f, 0x77, 0xbc, 0xf8, 0x6c, 0xd7, 0x99, 0x43, 0x90, 0x11},
			expected: "507f1f77bcf86cd799439011",
		},
		{
			name:     "generic value",
			input:    42,
			expected: "42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDistinctValue(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseIndex(t *testing.T) {
	tests := []struct {
		name       string
		indexDoc   bson.M
		wantName   string
		wantKeys   int
		wantUnique bool
	}{
		{
			name: "simple single field index",
			indexDoc: bson.M{
				"name": "email_unique",
				"key": bson.D{
					{Key: "email", Value: int32(1)},
				},
				"unique": true,
			},
			wantName:   "email_unique",
			wantKeys:   1,
			wantUnique: true,
		},
		{
			name: "compound index",
			indexDoc: bson.M{
				"name": "status_date",
				"key": bson.D{
					{Key: "status", Value: int32(1)},
					{Key: "createdAt", Value: int32(-1)},
				},
				"unique": false,
			},
			wantName:   "status_date",
			wantKeys:   2,
			wantUnique: false,
		},
		{
			name: "index with text type",
			indexDoc: bson.M{
				"name": "text_index",
				"key": bson.D{
					{Key: "content", Value: "text"},
				},
			},
			wantName:   "text_index",
			wantKeys:   1,
			wantUnique: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := bson.Marshal(tt.indexDoc)
			require.NoError(t, err)

			idx := parseIndex(raw)
			assert.Equal(t, tt.wantName, idx.Name)
			assert.Equal(t, tt.wantKeys, len(idx.Keys))
			assert.Equal(t, tt.wantUnique, idx.Unique)
			assert.NotEmpty(t, idx.Label)
		})
	}
}
