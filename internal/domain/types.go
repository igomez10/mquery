package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type IndexMeta struct {
	Name   string
	Keys   bson.D
	Unique bool
	Label  string
}

type FieldDistinct struct {
	FieldName string
	Values    []string
	LowCard   bool
}

type QueryCondition struct {
	Field    string
	Operator string
	Value    string
}

type QueryResults struct {
	Docs     []bson.M
	Total    int64
	Page     int
	PageSize int
	Elapsed  time.Duration
}
