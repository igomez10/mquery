package app

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ignacio/mquery/internal/domain"
	"github.com/ignacio/mquery/internal/ui"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type resultsModel struct {
	table     table.Model
	docs      []bson.M
	columns   []string
	total     int64
	page      int
	pageSize  int
	elapsed   time.Duration
	filter    bson.D
	width     int
	height    int
	copied    bool
	clipboard Clipboard
}

func newResultsModel(results domain.QueryResults, filter bson.D, width, height int, clipboard Clipboard) resultsModel {
	columns := detectColumns(results.Docs)

	cols := make([]table.Column, len(columns))
	colWidth := 20
	if len(columns) > 0 && width > 0 {
		colWidth = (width - 4) / len(columns)
		if colWidth < 10 {
			colWidth = 10
		}
		if colWidth > 50 {
			colWidth = 50
		}
	}

	for i, c := range columns {
		cols[i] = table.Column{Title: c, Width: colWidth}
	}

	rows := make([]table.Row, len(results.Docs))
	for i, doc := range results.Docs {
		row := make(table.Row, len(columns))
		for j, col := range columns {
			val, ok := doc[col]
			if !ok {
				row[j] = ""
			} else {
				row[j] = formatValue(val)
			}
		}
		rows[i] = row
	}

	tableHeight := height - 8
	if tableHeight < 5 {
		tableHeight = 5
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ui.ColorMuted).
		BorderBottom(true).
		Bold(true).
		Foreground(ui.ColorPrimary)
	s.Selected = s.Selected.
		Foreground(ui.ColorText).
		Background(ui.ColorSurface).
		Bold(false)
	t.SetStyles(s)

	return resultsModel{
		table:     t,
		docs:      results.Docs,
		columns:   columns,
		total:     results.Total,
		page:      results.Page,
		pageSize:  results.PageSize,
		elapsed:   results.Elapsed,
		filter:    filter,
		width:     width,
		height:    height,
		clipboard: clipboard,
	}
}

func detectColumns(docs []bson.M) []string {
	seen := make(map[string]bool)
	var order []string

	// Always put _id first
	seen["_id"] = true
	order = append(order, "_id")

	for _, doc := range docs {
		keys := make([]string, 0, len(doc))
		for k := range doc {
			if k != "_id" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !seen[k] {
				seen[k] = true
				order = append(order, k)
			}
		}
	}

	return order
}

func formatValue(v interface{}) string {
	switch val := v.(type) {
	case primitive.ObjectID:
		return val.Hex()
	case primitive.DateTime:
		return val.Time().Format(time.RFC3339)
	case nil:
		return "null"
	case bool:
		if val {
			return "true"
		}
		return "false"
	case string:
		if len(val) > 50 {
			return val[:47] + "..."
		}
		return val
	case primitive.A:
		j, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", val)
		}
		s := string(j)
		if len(s) > 50 {
			s = s[:47] + "..."
		}
		return s
	default:
		s := fmt.Sprintf("%v", val)
		if len(s) > 50 {
			s = s[:47] + "..."
		}
		return s
	}
}

func (m resultsModel) Init() tea.Cmd {
	return nil
}

func (m resultsModel) Update(msg tea.Msg) (resultsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "n":
			maxPage := int(m.total-1) / m.pageSize
			if m.page < maxPage {
				return m, func() tea.Msg { return pageCmdMsg{page: m.page + 1} }
			}
		case "p":
			if m.page > 0 {
				return m, func() tea.Msg { return pageCmdMsg{page: m.page - 1} }
			}
		case "c":
			filterJSON := filterToJSON(m.filter)
			if m.clipboard != nil {
				if err := m.clipboard.WriteAll(filterJSON); err == nil {
					m.copied = true
				}
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m resultsModel) View() string {
	start := m.page*m.pageSize + 1
	end := start + len(m.docs) - 1
	if len(m.docs) == 0 {
		start = 0
		end = 0
	}

	status := ui.StatusBarStyle.Render(
		fmt.Sprintf("Results %d–%d of %d | took %s | Page %d",
			start, end, m.total,
			m.elapsed.Truncate(time.Millisecond),
			m.page+1,
		),
	)

	copyStatus := ""
	if m.copied {
		copyStatus = ui.SuccessStyle.Render(" | Filter copied!")
	}

	help := ui.HelpBarStyle.Render("n: next page | p: prev page | c: copy filter | esc: back | q: quit")

	return status + copyStatus + "\n" +
		m.table.View() + "\n" +
		help
}

func filterToJSON(filter bson.D) string {
	m := bson.M{}
	for _, e := range filter {
		m[e.Key] = e.Value
	}
	j, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(j)
}
