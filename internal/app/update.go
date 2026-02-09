package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/ignacio/mquery/internal/domain"
	"github.com/ignacio/mquery/internal/ui"
)

func (m *Model) Init() tea.Cmd {
	var cmds []tea.Cmd

	if m.store != nil {
		cmds = append(cmds, loadDBsCmd(m.store, m.config.ListTimeout))
		cmds = append(cmds, m.spinner.Tick)
	} else if m.form != nil {
		cmds = append(cmds, m.form.Init())
	}

	return tea.Batch(cmds...)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.screen == screenResults || m.screen == screenError {
				return m, tea.Quit
			}
		case "esc":
			return m.goBack()
		}

	case connectDoneMsg:
		m.store = msg.store
		m.screen = screenLoading
		return m, tea.Batch(loadDBsCmd(m.store, m.config.ListTimeout), m.spinner.Tick)

	case dbsLoadedMsg:
		if len(msg.databases) == 0 {
			m.screen = screenError
			m.errMsg = "No databases found"
			return m, nil
		}
		m.formDB = msg.databases[0]
		m.form = ui.BuildDBForm(msg.databases, &m.formDB)
		m.screen = screenSelectDB
		return m, m.form.Init()

	case collectionsLoadedMsg:
		if len(msg.collections) == 0 {
			m.screen = screenError
			m.errMsg = "No collections found in " + m.db
			return m, nil
		}
		m.formCollection = msg.collections[0]
		m.form = ui.BuildCollectionForm(msg.collections, &m.formCollection)
		m.screen = screenSelectCollection
		return m, m.form.Init()

	case indexesLoadedMsg:
		if len(msg.indexes) == 0 {
			m.screen = screenError
			m.errMsg = "No indexes found"
			return m, nil
		}
		m.indexes = msg.indexes
		m.formIndex = msg.indexes[0].Name
		m.form = ui.BuildIndexForm(msg.indexes, &m.formIndex)
		m.screen = screenSelectIndex
		return m, m.form.Init()

	case distinctLoadedMsg:
		m.fieldVals = msg.fields
		idx := m.indexInfo
		m.operators = make([]string, len(idx.Keys))
		m.values = make([]string, len(idx.Keys))
		for i := range m.operators {
			m.operators[i] = "="
		}
		m.form = ui.BuildQueryForm(*idx, m.fieldVals, m.operators, m.values)
		m.screen = screenBuildQuery
		return m, m.form.Init()

	case queryResultsMsg:
		m.results = newResultsModel(msg.results, m.filter, m.width, m.height, m.config.Clipboard)
		m.screen = screenResults
		return m, nil

	case pageCmdMsg:
		m.screen = screenLoading
		return m, tea.Batch(
			executeQueryCmd(m.store, m.db, m.collection, m.filter, *m.indexInfo, msg.page, m.config.PageSize, m.config.QueryTimeout),
			m.spinner.Tick,
		)

	case errMsg:
		m.screen = screenError
		m.errMsg = msg.err.Error()
		return m, nil
	}

	// Delegate to active sub-model
	switch m.screen {
	case screenLoading:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case screenResults:
		var cmd tea.Cmd
		m.results, cmd = m.results.Update(msg)
		return m, cmd

	case screenConnect, screenSelectDB, screenSelectCollection, screenSelectIndex, screenBuildQuery:
		if m.form != nil {
			form, cmd := m.form.Update(msg)
			if f, ok := form.(*huh.Form); ok {
				m.form = f
				if f.State == huh.StateCompleted {
					return m.onFormComplete()
				}
			}
			return m, cmd
		}
	}

	return m, nil
}

func (m *Model) onFormComplete() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenConnect:
		m.uri = m.formURI
		if m.uri == "" {
			m.uri = "mongodb://localhost:27017"
		}
		m.screen = screenLoading
		return m, tea.Batch(connectCmd(m.connector, m.uri, m.config.ConnectTimeout), m.spinner.Tick)

	case screenSelectDB:
		m.db = m.formDB
		m.screen = screenLoading
		return m, tea.Batch(loadCollectionsCmd(m.store, m.db, m.config.ListTimeout), m.spinner.Tick)

	case screenSelectCollection:
		m.collection = m.formCollection
		m.screen = screenLoading
		return m, tea.Batch(loadIndexesCmd(m.store, m.db, m.collection, m.config.ListTimeout), m.spinner.Tick)

	case screenSelectIndex:
		for i := range m.indexes {
			if m.indexes[i].Name == m.formIndex {
				m.indexInfo = &m.indexes[i]
				break
			}
		}
		m.screen = screenLoading
		return m, tea.Batch(
			loadDistinctValuesCmd(m.store, m.db, m.collection, *m.indexInfo, m.config.DistinctTimeout),
			m.spinner.Tick,
		)

	case screenBuildQuery:
		var conditions []domain.QueryCondition
		for i, key := range m.indexInfo.Keys {
			conditions = append(conditions, domain.QueryCondition{
				Field:    key.Key,
				Operator: m.operators[i],
				Value:    m.values[i],
			})
		}
		m.filter = buildBSONFilter(conditions)
		m.screen = screenLoading
		return m, tea.Batch(
			executeQueryCmd(m.store, m.db, m.collection, m.filter, *m.indexInfo, 0, m.config.PageSize, m.config.QueryTimeout),
			m.spinner.Tick,
		)
	}

	return m, nil
}

func (m *Model) goBack() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenConnect:
		return m, tea.Quit

	case screenSelectDB:
		m.screen = screenLoading
		m.db = ""
		return m, tea.Batch(loadDBsCmd(m.store, m.config.ListTimeout), m.spinner.Tick)

	case screenSelectCollection:
		m.collection = ""
		m.screen = screenLoading
		return m, tea.Batch(loadCollectionsCmd(m.store, m.db, m.config.ListTimeout), m.spinner.Tick)

	case screenSelectIndex:
		m.indexInfo = nil
		m.indexes = nil
		m.screen = screenLoading
		return m, tea.Batch(loadIndexesCmd(m.store, m.db, m.collection, m.config.ListTimeout), m.spinner.Tick)

	case screenBuildQuery:
		m.screen = screenLoading
		return m, tea.Batch(
			loadDistinctValuesCmd(m.store, m.db, m.collection, *m.indexInfo, m.config.DistinctTimeout),
			m.spinner.Tick,
		)

	case screenResults:
		m.screen = screenLoading
		return m, tea.Batch(
			loadDistinctValuesCmd(m.store, m.db, m.collection, *m.indexInfo, m.config.DistinctTimeout),
			m.spinner.Tick,
		)

	case screenError:
		m.screen = screenConnect
		m.formURI = m.uri
		m.form = ui.BuildConnectForm(&m.formURI)
		m.errMsg = ""
		return m, m.form.Init()
	}

	return m, nil
}

func (m *Model) View() string {
	header := ui.TitleStyle.Render("mquery") + "\n" + ui.RenderBreadcrumb(m.db, m.collection, m.indexInfo) + "\n\n"

	switch m.screen {
	case screenLoading:
		return header + m.spinner.View() + " Loading...\n"

	case screenError:
		return header +
			ui.ErrorStyle.Render("Error: "+m.errMsg) + "\n\n" +
			ui.HelpBarStyle.Render("esc: go back | q: quit") + "\n"

	case screenResults:
		return header + m.results.View() + "\n"

	case screenConnect, screenSelectDB, screenSelectCollection, screenSelectIndex, screenBuildQuery:
		if m.form != nil {
			return header + m.form.View() + "\n" +
				ui.HelpBarStyle.Render(fmt.Sprintf("esc: back | ctrl+c: quit")) + "\n"
		}
	}

	return header
}
