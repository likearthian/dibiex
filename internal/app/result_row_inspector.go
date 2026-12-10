package app

import (
	"fmt"
	"strconv"
	"strings"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

type resultRowInspection struct {
	snapshot *queryResultTab
	index    int
	fields   []database.Property
	expanded map[string]bool
}

func (a *App) clearResultInspector() {
	a.inspectResultRows = false
	a.inspectorResult = nil
}

func (a *App) syncResultRow(snapshot *queryResultTab, index int) {
	if snapshot == nil || index < 0 || index >= len(a.result.Rows) {
		a.inspectorResult = nil
		return
	}
	row := a.inspectorResult
	if row == nil || row.snapshot != snapshot || row.index != index {
		row = &resultRowInspection{
			snapshot: snapshot,
			index:    index,
			expanded: map[string]bool{},
		}
		adobe := a.client.Settings().IsAdobeQueryService()
		budget := database.MaxInteractiveCellBytes
		for i, name := range a.result.Columns {
			raw := a.result.Rows[index][i]
			field := database.Property{Name: name, Value: raw}
			trimmed := strings.TrimSpace(raw)
			if len(raw) <= budget && (strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[")) {
				budget -= len(raw)
				if nodes := structuredCellNodes(adobe, name, trimmed, resultColumnKind(a.result, i), a.result.RecordFields[i]); len(nodes) > 0 {
					field = nodes[0]
					field.Name = name
				}
			}
			row.fields = append(row.fields, field)
		}
		a.inspectorResult = row
	}
}

func (a *App) resultRowInspector(c *ui.Context, k palette) {
	row := a.inspectorResult
	tab := a.currentEditor()
	if row == nil || tab == nil || row.snapshot != tab.execution.activeResult ||
		a.output || a.selected < 0 || (a.hideResults && tab.tableView == nil) {
		ui.Text(c, "Select a result row or cell.").Padding(12).FontSize(12).TextColor(k.muted)
		return
	}
	inspectorHeading(c, k, fmt.Sprintf("Row %d", row.index+1), "Result row", "", "table", "Inspected result row "+strconv.Itoa(row.index+1), nil)
	ui.Scroll(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8).Children(func() {
			expandableValueTree(c, k, row.fields, row.expanded, "result-row", 0, nil)
		})
	})
}
