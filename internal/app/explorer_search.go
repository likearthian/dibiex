package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

const explorerObjectLimit = 100

type explorerSchemaSearch struct {
	schemaID string
	query    string
	focus    bool
	remote   *datasetSearch
}

type datasetSearch struct {
	query   string
	cancel  context.CancelFunc
	tables  []database.Table
	loading bool
	more    bool
	err     error
}

func (search explorerSchemaSearch) resultsFor(query string) []database.Table {
	if search.remote != nil && search.remote.query == query {
		return search.remote.tables
	}
	return nil
}

func (a *App) clearSchemaSearch() {
	if search := a.explorerSearch.remote; search != nil {
		search.cancel()
	}
	a.explorerSearch = explorerSchemaSearch{}
}

func (a *App) searchBigQueryDataset(schema database.Schema, query string) {
	state := &a.explorerSearch
	if state.remote != nil {
		if state.remote.query == query {
			return
		}
		state.remote.cancel()
		state.remote = nil
	}
	if query == "" || a.closed || a.client == nil || a.win == nil {
		return
	}
	client, win := a.client, a.win
	ctx, cancel := context.WithTimeout(a.connectionContext(), 45*time.Second)
	request := &datasetSearch{query: query, cancel: cancel, loading: true}
	state.remote = request
	go func() {
		defer cancel()
		debounce := time.NewTimer(300 * time.Millisecond)
		defer debounce.Stop()
		select {
		case <-ctx.Done():
			return
		case <-debounce.C:
		}
		tables, more, err := client.SearchBigQueryTables(ctx, schema, query, explorerObjectLimit)
		win.Update(func() {
			if a.closed || a.client != client || a.explorerSearch.remote != request {
				return
			}
			request.tables, request.more, request.err, request.loading = tables, more, err, false
		})
	}()
}

type explorerSearchDisclosure struct {
	filter, schemaID string
	open             map[string]bool
	collapsed        bool
}

func (a *App) searchTreeDisclosure() *explorerSearchDisclosure {
	state := &a.searchDisclosure
	if state.filter != a.filter || state.schemaID != a.explorerSearch.schemaID {
		*state = explorerSearchDisclosure{filter: a.filter, schemaID: a.explorerSearch.schemaID}
	}
	return state
}

func (a *App) explorerBranchOpen(key string, open, reveal bool) bool {
	state := a.searchTreeDisclosure()
	if !reveal {
		return open
	}
	if override, ok := state.open[key]; ok {
		return override
	}
	return !state.collapsed || key == "connection"
}

func (a *App) setSearchBranchOpen(key string, open bool) {
	state := a.searchTreeDisclosure()
	if state.open == nil {
		state.open = make(map[string]bool)
	}
	state.open[key] = open
}

func (a *App) discoverExplorerSearch(c *ui.Context, k palette) {
	if a.win == nil || strings.TrimSpace(a.filter) == "" || a.client == nil {
		return
	}
	hidden := a.explorerVisibility().ExplorerHiddenSchemas
	next, pending, failed := -1, false, false
	for i, schema := range a.schemas {
		id := schema.ID()
		if schema.Loaded || hidden[id] {
			continue
		}
		switch {
		case a.schemaIsLoading(id):
			pending = true
		case a.schemaErrors[id] != "":
			failed = true
		case next == -1:
			next = i
		}
	}
	if next >= 0 && !pending {
		a.loadSchema(next)
	}
	if pending || next >= 0 {
		ui.Text(c, "Searching unopened schemas and datasets…").Margin(0, 8, 4, 8).FontSize(11).TextColor(k.muted)
	} else if failed {
		ui.Text(c, "Some schemas or datasets could not be searched.").Margin(0, 8, 4, 8).FontSize(11).TextColor(k.danger)
		if ui.Button(c.Key("retry-explorer-search"), "Retry search").Margin(0, 8, 4, 8).Clicked() {
			for _, schema := range a.schemas {
				if !schema.Loaded && !hidden[schema.ID()] {
					delete(a.schemaErrors, schema.ID())
				}
			}
		}
	}
}

func (a *App) explorerSearchIncomplete(projects []string, hidden map[string]bool) bool {
	if a.win == nil {
		return false
	}
	for _, schema := range a.schemas {
		if !schema.Loaded && !hidden[schema.ID()] && (len(projects) == 0 || schema.Project == projects[0]) {
			return true
		}
	}
	return false
}

func schemaSearchLabel(schema database.Schema) string {
	if schema.Project != "" {
		return schema.Project + "." + schema.Name
	}
	return schema.Name
}

func (a *App) scopedSearchOpens(key string) bool {
	id := a.explorerSearch.schemaID
	if id == "" {
		return false
	}
	project, _, _ := strings.Cut(id, "\x00")
	return key == "connection" || strings.HasPrefix(key, "database:") || key == "project:"+project || key == "schema:"+id || strings.HasPrefix(key, "group:"+id+":")
}

func (a *App) searchSchema(schema database.Schema) {
	a.activateConnection()
	filter := a.filter
	a.filter = ""
	if a.explorerSearch.schemaID != schema.ID() {
		a.clearSchemaSearch()
		a.explorerSearch.schemaID = schema.ID()
		if schema.Partial {
			a.explorerSearch.query = filter
		}
	}
	a.explorerSearch.focus = true
}

func (a *App) schemaSearchInput(c *ui.Context, k palette, schema database.Schema, shift int) {
	ui.Column(c.Key("schema-search:"+schema.ID())).FillWidth().MinWidth(0).Padding(4, 8, 6, min(float32(26+shift*18), max(float32(8), a.explorerWidth-160))).Gap(4).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Search in "+schema.Name).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(k.muted).Tooltip(schemaSearchLabel(schema))
			if toolButton(c, k, "x", "Close schema search", false).Clicked() {
				a.clearSchemaSearch()
			}
		})
		if a.explorerSearch.schemaID != schema.ID() {
			return
		}
		input := ui.TextInput(c.Key("schema-object-filter"), &a.explorerSearch.query).FillWidth().MinWidth(0).Placeholder("Search table or view names…").Label("Search within schema or dataset")
		if schema.Partial {
			query := strings.ToLower(strings.TrimSpace(a.explorerSearch.query))
			a.searchBigQueryDataset(schema, query)
			if search := a.explorerSearch.remote; search != nil {
				switch {
				case search.loading:
					ui.Text(c, "Searching dataset…").FontSize(11).TextColor(k.muted)
				case search.err != nil:
					ui.Text(c, "Could not search dataset").FontSize(11).TextColor(k.danger).Tooltip(search.err.Error())
					if ui.Button(c, "Retry search").Clicked() {
						a.explorerSearch.remote = nil
						a.searchBigQueryDataset(schema, query)
					}
				case len(search.tables) == 0:
					ui.Text(c, "No matching tables or views").FontSize(11).TextColor(k.muted)
				case search.more:
					ui.Text(c, fmt.Sprintf("Showing %d matches. Refine your search.", explorerObjectLimit)).FontSize(11).TextColor(k.muted)
				}
			}
		}
		if a.explorerSearch.focus {
			input.Focus().ScrollIntoView()
			a.explorerSearch.focus = false
		}
	})
}

func (a *App) searchMoreRow(c *ui.Context, k palette, schema database.Schema, group string, shift int, total int) {
	indent := min(float32(68+shift*18), max(float32(8), a.explorerWidth-100))
	ui.Column(c.Key("search-more:"+schema.ID()+":"+group)).FillWidth().MinWidth(0).Padding(2, 8, 6, indent).Gap(2).Children(func() {
		if total > 0 {
			ui.Text(c, fmt.Sprintf("Showing %d of %d", explorerObjectLimit, total)).SingleLine().FontSize(10).TextColor(k.muted)
		}
		if total > 0 && a.explorerSearch.schemaID == schema.ID() && a.explorerSearch.query != "" {
			ui.Text(c, "Refine search to see other matches").SingleLine().FontSize(10).TextColor(k.muted)
		}
		link := ui.ButtonBase(c).Cursor(ui.CursorPointer).Height(24).FillWidth().MinWidth(0).Label("Search for more in " + schemaSearchLabel(schema) + " " + group).Tooltip("Search within " + schema.Name)
		link.Children(func() { ui.Text(c, "Search for more…").SingleLine().FontSize(12).TextColor(k.accent) })
		if link.Clicked() {
			a.searchSchema(schema)
		}
	})
}
