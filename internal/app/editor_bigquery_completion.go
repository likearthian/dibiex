package app

import (
	"context"
	"strings"
	"time"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui/editor"
)

type bigQueryCompletionRequest struct {
	input string
	editor.CompletionRequest
}

func bigQueryCompletionSchema(c completionContext, schemas []database.Schema, settings database.Config) *database.Schema {
	if c.blocked || !c.tables {
		return nil
	}
	if scope, _ := inferCompletionScope(c, database.BigQuery, nil, nil); scope != nil && !scope.tableContext(c.caret) {
		return nil
	}
	defaultDataset := bigQueryDefaultDataset(settings)
	project, dataset := defaultDataset.Project, defaultDataset.Name
	switch len(c.qualifier) {
	case 0:
		if len(c.before) == 0 {
			return nil
		}
		last := c.before[len(c.before)-1]
		if !last.keyword("FROM") && !last.keyword("JOIN") && !last.keyword("UPDATE") && !last.keyword("INTO") && last.text != "," {
			return nil
		}
	case 1:
		project, dataset = "", c.qualifier[0]
	case 2:
		project, dataset = c.qualifier[0], c.qualifier[1]
	default:
		return nil
	}
	var match *database.Schema
	for i := range schemas {
		schema := &schemas[i]
		if dataset == "" {
			// With no default dataset, a single known large dataset is an
			// unambiguous search scope. Its suggestions are fully qualified.
			if !schema.Partial {
				continue
			}
		} else if !strings.EqualFold(dataset, schema.Name) || project != "" && !strings.EqualFold(project, schema.Project) {
			continue
		}
		if match != nil {
			return nil
		}
		match = schema
	}
	if match != nil && (!match.Loaded || match.Partial) {
		return match
	}
	return nil
}

func (a *App) completeBigQueryTables(t *queryTab, r editor.CompletionRequest, input string, c completionContext, schema database.Schema) {
	t.bigQueryCompletion = &bigQueryCompletionRequest{input: input, CompletionRequest: r}
	if c.prefix == "" {
		return
	}
	client, win, version, id := a.client, a.win, a.metadataVersion, t.completionID
	ctx, cancel := context.WithTimeout(a.connectionContext(), 15*time.Second)
	t.completionCancel = cancel
	go func() {
		defer cancel()
		timer := time.NewTimer(250 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		tables, err := client.CompleteBigQueryTables(ctx, schema, c.prefix, explorerObjectLimit)
		if err != nil || ctx.Err() != nil {
			return
		}
		win.Update(func() {
			if a.client != client || a.metadataVersion != version || !t.state.Focused() || !a.completionCurrent(t, r, id) {
				return
			}
			t.completionCancel = nil
			items := bigQueryCompletionItems(c, schema, tables, a.schemas, a.metadata, a.bigQueryProjects())
			t.state.ShowCompletions(c.start, items)
		})
	}()
}

func bigQueryCompletionItems(c completionContext, schema database.Schema, tables []database.Table, schemas []database.Schema, metadata map[string]database.TableMetadata, projects []string) []editor.Completion {
	// Keep remote matches in this completion request. The explorer's preview
	// and the on-disk catalog still have their own bounds and refresh rules.
	local := make([]database.Schema, 0, len(schemas))
	for _, current := range schemas {
		if current.ID() != schema.ID() {
			local = append(local, current)
			continue
		}
		seen := make(map[string]bool, len(tables))
		merged := append([]database.Table(nil), tables...)
		for _, table := range tables {
			seen[table.ID()] = true
		}
		for _, table := range current.Tables {
			if !seen[table.ID()] {
				merged = append(merged, table)
			}
		}
		current.Tables = merged
		local = append([]database.Schema{current}, local...)
	}
	items, _ := sqlCompletions(c, database.BigQuery, local, metadata, projects...)
	return items
}

// MyGo can filter an existing menu without calling the provider. Continue a
// targeted lookup when typing changes only the relation prefix.
func (a *App) continueBigQueryCompletion(t *queryTab) {
	prior := t.bigQueryCompletion
	if prior == nil {
		return
	}
	sel := t.state.Selection()
	if sel.Anchor != sel.Head {
		t.cancelCompletion()
		return
	}
	r := editor.CompletionRequest{Offset: sel.Head, Version: t.state.Buffer.Version()}
	if prior.Version == r.Version {
		if prior.Offset != r.Offset {
			t.cancelCompletion()
		}
		return
	}
	sql := t.state.Buffer.String()
	old := sqlCompletionContext(prior.input, prior.Offset, database.BigQuery)
	next := sqlCompletionContext(sql, r.Offset, database.BigQuery)
	if next.blocked || old.start != next.start || prior.input[:old.start] != sql[:next.start] || prior.input[prior.Offset:] != sql[r.Offset:] {
		t.cancelCompletion()
		return
	}
	a.completeSQL(t, r)
}
