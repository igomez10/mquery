package app

import (
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/ignacio/mquery/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func buildBSONFilter(conditions []domain.QueryCondition) bson.D {
	filter := bson.D{}

	for _, c := range conditions {
		if c.Operator == "(skip)" || c.Value == "" || c.Value == "(any)" {
			continue
		}

		typedVal := inferTypedValue(c.Value)

		switch c.Operator {
		case "=":
			filter = append(filter, bson.E{Key: c.Field, Value: typedVal})
		case "!=":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$ne": typedVal}})
		case ">":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$gt": typedVal}})
		case ">=":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$gte": typedVal}})
		case "<":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$lt": typedVal}})
		case "<=":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$lte": typedVal}})
		case "regex":
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$regex": c.Value}})
		case "exists":
			exists := strings.ToLower(c.Value) == "true"
			filter = append(filter, bson.E{Key: c.Field, Value: bson.M{"$exists": exists}})
		}
	}

	return filter
}

func inferTypedValue(s string) interface{} {
	// ObjectID: 24 hex chars
	if len(s) == 24 {
		if bytes, err := hex.DecodeString(s); err == nil && len(bytes) == 12 {
			var oid primitive.ObjectID
			copy(oid[:], bytes)
			return oid
		}
	}

	// Boolean
	if strings.EqualFold(s, "true") {
		return true
	}
	if strings.EqualFold(s, "false") {
		return false
	}

	// Null
	if strings.EqualFold(s, "null") {
		return nil
	}

	// Integer
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}

	// Float
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	// Default: string
	return s
}
