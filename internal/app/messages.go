package app

import "github.com/ignacio/mquery/internal/domain"

type connectDoneMsg struct {
	store Store
}

type dbsLoadedMsg struct {
	databases []string
}

type collectionsLoadedMsg struct {
	collections []string
}

type indexesLoadedMsg struct {
	indexes []domain.IndexMeta
}

type distinctLoadedMsg struct {
	fields []domain.FieldDistinct
}

type queryResultsMsg struct {
	results domain.QueryResults
}

type pageCmdMsg struct {
	page int
}

type errMsg struct {
	err error
}
