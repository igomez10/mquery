package app

import (
	"context"
	"fmt"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ignacio/mquery/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func connectCmd(connector Connector, uri string, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if connector == nil {
			return errMsg{err: fmt.Errorf("no connector configured")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		store, err := connector.Connect(ctx, uri)
		if err != nil {
			return errMsg{err: fmt.Errorf("connection failed: %w", err)}
		}

		return connectDoneMsg{store: store}
	}
}

func loadDBsCmd(store Store, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return errMsg{err: fmt.Errorf("no store available")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		dbs, err := store.ListDatabases(ctx)
		if err != nil {
			return errMsg{err: fmt.Errorf("list databases: %w", err)}
		}
		sort.Strings(dbs)
		return dbsLoadedMsg{databases: dbs}
	}
}

func loadCollectionsCmd(store Store, db string, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return errMsg{err: fmt.Errorf("no store available")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		colls, err := store.ListCollections(ctx, db)
		if err != nil {
			return errMsg{err: fmt.Errorf("list collections: %w", err)}
		}
		sort.Strings(colls)
		return collectionsLoadedMsg{collections: colls}
	}
}

func loadIndexesCmd(store Store, db, coll string, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return errMsg{err: fmt.Errorf("no store available")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		indexes, err := store.ListIndexes(ctx, db, coll)
		if err != nil {
			return errMsg{err: fmt.Errorf("list indexes: %w", err)}
		}

		return indexesLoadedMsg{indexes: indexes}
	}
}

func loadDistinctValuesCmd(store Store, db, coll string, idx domain.IndexMeta, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return errMsg{err: fmt.Errorf("no store available")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		fields, err := store.DistinctValues(ctx, db, coll, idx)
		if err != nil {
			return errMsg{err: fmt.Errorf("distinct values: %w", err)}
		}
		return distinctLoadedMsg{fields: fields}
	}
}

func executeQueryCmd(store Store, db, coll string, filter bson.D, idx domain.IndexMeta, page, pageSize int, timeout time.Duration) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return errMsg{err: fmt.Errorf("no store available")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		start := time.Now()
		results, err := store.Query(ctx, db, coll, filter, idx, page, pageSize)
		if err != nil {
			return errMsg{err: fmt.Errorf("query: %w", err)}
		}
		results.Page = page
		results.PageSize = pageSize
		results.Elapsed = time.Since(start)

		return queryResultsMsg{results: results}
	}
}
