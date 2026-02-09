package app

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/huh"
	"github.com/ignacio/mquery/internal/domain"
	"github.com/ignacio/mquery/internal/ui"
	"go.mongodb.org/mongo-driver/bson"
)

type screen int

const (
	screenConnect screen = iota
	screenSelectDB
	screenSelectCollection
	screenSelectIndex
	screenBuildQuery
	screenLoading
	screenResults
	screenError
)

type Model struct {
	// Dependencies
	connector Connector
	store     Store
	config    Config

	// MongoDB state
	uri        string
	db         string
	collection string
	indexes    []domain.IndexMeta
	indexInfo  *domain.IndexMeta
	fieldVals  []domain.FieldDistinct
	filter     bson.D

	// Query form state
	operators []string
	values    []string

	// Navigation
	screen     screen
	prevScreen screen

	// Sub-models
	form    *huh.Form
	results resultsModel
	spinner spinner.Model

	// UI state
	width  int
	height int
	errMsg string

	// Form value holders
	formURI        string
	formDB         string
	formCollection string
	formIndex      string
}

func NewModel(connector Connector, store Store, uri string, cfg Config) *Model {
	defaults := DefaultConfig()
	if cfg.PageSize == 0 {
		cfg.PageSize = defaults.PageSize
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = defaults.ConnectTimeout
	}
	if cfg.ListTimeout == 0 {
		cfg.ListTimeout = defaults.ListTimeout
	}
	if cfg.DistinctTimeout == 0 {
		cfg.DistinctTimeout = defaults.DistinctTimeout
	}
	if cfg.QueryTimeout == 0 {
		cfg.QueryTimeout = defaults.QueryTimeout
	}
	if cfg.Clipboard == nil {
		cfg.Clipboard = ui.SystemClipboard{}
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = ui.SpinnerStyle

	m := &Model{
		connector: connector,
		store:     store,
		uri:       uri,
		config:    cfg,
		spinner:   s,
	}

	if store != nil {
		m.screen = screenLoading
	} else {
		m.screen = screenConnect
		m.formURI = uri
		m.form = ui.BuildConnectForm(&m.formURI)
	}

	return m
}
