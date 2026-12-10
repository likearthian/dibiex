package app

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

const (
	maxFlattenedFields = 256
	maxFlattenedCells  = 500_000
)

type flattenedResult struct {
	result database.Result
	ready  bool
}

func (snapshot *queryResultTab) flattenedGridResult() *database.Result {
	if snapshot == nil || !snapshot.showFlat || snapshot.flat == nil ||
		!snapshot.flat.ready || len(snapshot.flat.result.Columns) == 0 {
		return nil
	}
	return &snapshot.flat.result
}

type flattenedField struct {
	name, kind string
	schema     []database.ResultField
	hasValue   bool
}

type flattenedValue struct {
	column int
	text   string
}

var resultPathEscapes = strings.NewReplacer("\\", "\\\\", ".", "\\.")

func flattenResult(ctx context.Context, result database.Result) database.Result {
	projection := database.Result{RecordFields: make(map[int][]database.ResultField)}
	expanded, extra := 0, 0
	for column, name := range result.Columns {
		if ctx.Err() != nil {
			return database.Result{}
		}
		available := min(maxFlattenedFields-expanded, maxFlattenedCells/max(1, len(result.Rows))-len(result.Columns)-extra+1)
		fields, values := flattenResultColumn(ctx, result, column, resultPathEscapes.Replace(name), available)
		if len(fields) == 0 {
			if schema, ok := result.RecordFields[column]; ok {
				projection.RecordFields[len(projection.Columns)] = schema
			}
			projection.Columns = append(projection.Columns, name)
			projection.ColumnTypes = append(projection.ColumnTypes, resultColumnKind(result, column))
			if projection.Rows != nil {
				for row, original := range result.Rows {
					projection.Rows[row] = append(projection.Rows[row], original[column])
					projection.Nulls[row] = append(projection.Nulls[row], result.IsNull(row, column))
				}
			}
			continue
		}
		if projection.Rows == nil {
			projection.Rows = make([][]string, len(result.Rows))
			projection.Nulls = make([][]bool, len(result.Rows))
			for row, original := range result.Rows {
				projection.Rows[row] = slices.Clone(original[:column])
				projection.Nulls[row] = make([]bool, column)
				for col := range column {
					projection.Nulls[row][col] = result.IsNull(row, col)
				}
			}
		}
		offsets := make([]int, len(fields))
		width := 0
		for i, field := range fields {
			// A null parent can appear in one row and have child fields in another.
			if !field.hasValue && slices.ContainsFunc(fields, func(other flattenedField) bool {
				return strings.HasPrefix(other.name, field.name+".")
			}) {
				continue
			}
			offsets[i] = width
			width++
			if field.schema != nil {
				projection.RecordFields[len(projection.Columns)] = field.schema
			}
			projection.Columns = append(projection.Columns, field.name)
			projection.ColumnTypes = append(projection.ColumnTypes, field.kind)
		}
		expanded += width
		extra += width - 1
		for row := range projection.Rows {
			start := len(projection.Rows[row])
			for range width {
				projection.Rows[row] = append(projection.Rows[row], "NULL")
				projection.Nulls[row] = append(projection.Nulls[row], true)
			}
			for _, cell := range values[row] {
				projection.Rows[row][start+offsets[cell.column]] = cell.text
				projection.Nulls[row][start+offsets[cell.column]] = false
			}
		}
	}
	if expanded == 0 {
		return database.Result{}
	}
	return projection
}

func flattenResultColumn(ctx context.Context, result database.Result, column int, name string, limit int) ([]flattenedField, map[int][]flattenedValue) {
	if limit <= 0 || strings.HasSuffix(resultColumnKind(result, column), "[]") {
		return nil, nil
	}
	schema, positional := result.RecordFields[column]
	fields := []flattenedField{}
	index := map[string]int{}
	values := map[int][]flattenedValue{}
	add := func(path string, field database.ResultField) (int, bool) {
		if i, ok := index[path]; ok {
			return i, true
		}
		if len(fields) == limit || len(path) > 512 {
			return 0, false
		}
		i := len(fields)
		index[path] = i
		fields = append(fields, flattenedField{name: path, kind: field.Type, schema: field.Fields})
		return i, true
	}
	if positional && !walkResultRecord(name, schema, nil, 0, func(path string, field database.ResultField, _ *database.Property) bool {
		_, ok := add(path, field)
		return ok
	}) {
		return nil, nil
	}
	for row, cells := range result.Rows {
		if ctx.Err() != nil {
			return nil, nil
		}
		raw := strings.TrimSpace(cells[column])
		if result.IsNull(row, column) || raw == "null" {
			continue
		}
		if !positional && !strings.HasPrefix(raw, "{") {
			return nil, nil
		}
		nodes := jsonCellTree(raw)
		if len(nodes) != 1 {
			return nil, nil
		}
		visit := func(path string, field database.ResultField, value *database.Property) bool {
			i, ok := add(path, field)
			if ok && value != nil && value.Value != "null" {
				fields[i].hasValue = true
				text := value.Value
				if value.Value == "Array" || value.Value == "Object" {
					var buf bytes.Buffer
					writePropertyJSON(&buf, *value)
					text = buf.String()
				} else {
					text = resultFieldCopyText(*value)
				}
				values[row] = append(values[row], flattenedValue{i, text})
			}
			return ok
		}
		if positional {
			if !walkResultRecord(name, schema, &nodes[0], 0, visit) {
				return nil, nil
			}
		} else if !walkResultObject(name, nodes[0], visit) {
			return nil, nil
		}
	}
	return fields, values
}

func walkResultObject(prefix string, node database.Property, visit func(string, database.ResultField, *database.Property) bool) bool {
	for _, child := range node.Children {
		path := prefix + "." + resultPathEscapes.Replace(child.Name)
		if child.Value == "Object" && len(child.Children) > 0 {
			if !walkResultObject(path, child, visit) {
				return false
			}
		} else if !visit(path, database.ResultField{}, &child) {
			return false
		}
	}
	return true
}

func walkResultRecord(prefix string, fields []database.ResultField, node *database.Property, depth int, visit func(string, database.ResultField, *database.Property) bool) bool {
	if depth > 24 || (node != nil && (node.Value != "Array" || len(node.Children) != len(fields))) {
		return false
	}
	for i, field := range fields {
		path := prefix + "." + resultPathEscapes.Replace(field.Name)
		var value *database.Property
		if node != nil && node.Children[i].Value != "null" {
			value = &node.Children[i]
		}
		if len(field.Fields) > 0 && !strings.HasSuffix(field.Type, "[]") {
			if !walkResultRecord(path, field.Fields, value, depth+1, visit) {
				return false
			}
		} else if !visit(path, field, value) {
			return false
		}
	}
	return true
}

func (a *App) buildFlattenedResult(tab *queryTab, snapshot *queryResultTab) {
	source, projection := snapshot.result, &flattenedResult{}
	snapshot.flat = projection
	apply := func(result database.Result) {
		if a.closed || snapshot.flat != projection || !slices.Contains(tab.execution.results, snapshot) {
			return
		}
		projection.result, projection.ready = result, true
		if snapshot.showFlat && len(result.Columns) > 0 {
			a.resetFlattenedGrid(tab, snapshot)
		}
	}
	if a.win == nil {
		apply(flattenResult(context.Background(), source))
		return
	}
	win, ctx := a.win, a.connectionContext()
	go func() {
		result := flattenResult(ctx, source)
		win.Update(func() { apply(result) })
	}()
}

func (a *App) resetFlattenedGrid(tab *queryTab, snapshot *queryResultTab) {
	view := &snapshot.view
	view.scope, view.hidden, view.order, view.sort = "", nil, nil, ui.SortOrder{}
	view.selection.Clear()
	snapshot.grid, snapshot.page, snapshot.selected = ui.ListState{}, 0, -1
	if tab.execution.activeResult == snapshot {
		e := &tab.execution
		e.grid, e.page, e.selected = snapshot.grid, snapshot.page, snapshot.selected
		if a.currentEditor() == tab {
			a.grid, a.page, a.selected = snapshot.grid, snapshot.page, snapshot.selected
		}
	}
}
