package app

import (
	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

type sqlDefinitionTarget struct {
	start, end int
	offset     int // Byte offset of a local definition, or -1 for a catalog object.
	table      database.Table
	schema     database.Schema // Catalog scope for an unresolved table path.
	lookup     database.Table  // Exact BigQuery identity awaiting metadata.
}

type pendingSQLDefinition struct {
	tab      *queryTab
	version  uint64
	offset   int
	schemaID string
	lookupID string
}

type sqlDefinitionCue struct {
	start, end int
	version    uint64
	x, y       float32
}

func (target *sqlDefinitionTarget) resolveTable(inference *sqlInference, path []string, defaults []database.Schema) bool {
	if inference.engine == database.BigQuery {
		var defaultDataset database.Schema
		if len(defaults) != 0 {
			defaultDataset = defaults[0]
		}
		path = bigQueryRelationPath(path, defaultDataset)
	}
	if table, ok := inference.table(path); ok {
		target.table = table
		return true
	}
	match := inference.relationSchema(path)
	if match == nil || match.Loaded && !match.Partial {
		return false
	}
	target.schema = database.Schema{Project: match.Project, Name: match.Name}
	if inference.engine == database.BigQuery {
		target.lookup = database.Table{Project: match.Project, Schema: match.Name, Name: path[len(path)-1]}
	}
	return true
}

func sqlDefinitionAt(sql string, offset int, engine database.Engine, adobe bool, schemas []database.Schema, defaults ...database.Schema) (sqlDefinitionTarget, bool) {
	if len(sql) > completionSQLLimit || offset < 0 || offset > len(sql) {
		return sqlDefinitionTarget{}, false
	}
	lo, hi := statementRange(sql, offset, engine)
	tokens, _ := sqlEditorTokens(sql[lo:hi], engine, true)
	if len(tokens) > 32768 {
		return sqlDefinitionTarget{}, false
	}
	caret := offset - lo
	index := -1
	for i, token := range tokens {
		if token.start > caret {
			break
		}
		if token.identifier && caret <= token.end {
			index = i
		}
	}
	if index < 0 {
		return sqlDefinitionTarget{}, false
	}
	token := tokens[index]
	scope, inference := inferCompletionScope(completionContext{statement: tokens, caret: token.start, adobe: adobe}, engine, schemas, nil)
	if scope == nil {
		return sqlDefinitionTarget{}, false
	}
	// A relation occurrence resolves independently of an alias with the same name.
	for _, source := range scope.sources {
		if len(source.path) == 0 || token.start < source.referenceStart || token.end > source.referenceEnd {
			continue
		}
		target := sqlDefinitionTarget{start: lo + source.referenceStart, end: lo + source.referenceEnd, offset: -1}
		if source.binding != nil {
			target.offset = lo + source.binding.definition.start
			return target, true
		}
		found := target.resolveTable(inference, source.path, defaults)
		return target, found
	}
	if alias, ok := scope.aliasAt(tokens, index); ok {
		destination := alias.name.start
		if destination == token.start {
			destination = alias.start
		}
		return sqlDefinitionTarget{start: lo + token.start, end: lo + token.end, offset: lo + destination}, true
	}
	// Only the leading identifier can be a relation alias. Fields and
	// namespaced function calls resolve separately from relation bindings.
	if index > 0 && tokens[index-1].text == "." || index+1 < len(tokens) && tokens[index+1].text == "(" {
		return sqlDefinitionTarget{}, false
	}
	name := inference.name(token.text)
	for current := scope; current != nil; current = current.parent {
		var match *inferredSource
		for _, source := range current.sources {
			if inference.name(source.name) == name {
				if match != nil {
					return sqlDefinitionTarget{}, false
				}
				match = source
			}
		}
		if match == nil {
			continue
		}
		target := sqlDefinitionTarget{start: lo + token.start, end: lo + token.end, offset: -1}
		switch {
		case match.definition.identifier && match.definition.start != token.start:
			target.offset = lo + match.definition.start
		case match.definition.identifier:
			return sqlDefinitionTarget{}, false
		case match.binding != nil:
			target.offset = lo + match.binding.definition.start
		default:
			found := target.resolveTable(inference, match.path, defaults)
			return target, found
		}
		return target, target.offset != target.start
	}
	return sqlDefinitionTarget{}, false
}

func (a *App) editorDefinitionAt(t *queryTab, offset int) (sqlDefinitionTarget, bool) {
	if a.closed || a.currentEditor() != t || t.state.Buffer.Len() > completionSQLLimit {
		return sqlDefinitionTarget{}, false
	}
	settings := a.client.Settings()
	target, ok := sqlDefinitionAt(t.state.Buffer.String(), offset, t.engine, settings.IsAdobeQueryService(), a.schemas, bigQueryDefaultDataset(settings))
	if target.lookup.Name != "" {
		if meta, found := a.metadata[target.lookup.ID()]; found {
			target.table = bigQueryLookupTable(target.lookup, meta)
		}
	}
	if !ok || target.offset >= 0 {
		return target, ok
	}
	visibility := a.explorerVisibility()
	schema := target.schema
	if target.table.Name != "" {
		schema = database.Schema{Project: target.table.Project, Name: target.table.Schema}
	}
	return target, !visibility.ExplorerHiddenSchemas[schema.ID()] && !visibility.ExplorerHiddenProjects[schema.Project]
}

func (a *App) goToSQLDefinition(t *queryTab, offset int) {
	a.pendingSQLDefinition = nil
	target, ok := a.editorDefinitionAt(t, offset)
	if !ok {
		return
	}
	if target.offset >= 0 {
		t.state.GoTo(t.state.Buffer.Pos(target.offset))
		return
	}
	if target.table.Name != "" {
		a.revealSQLTable(target.table)
		return
	}
	if a.win != nil && a.client != nil && target.lookup.Name != "" {
		a.pendingSQLDefinition = &pendingSQLDefinition{tab: t, version: t.state.Buffer.Version(), offset: offset, lookupID: target.lookup.ID()}
		a.loadTableMetadata(target.lookup)
		return
	}
	if a.win != nil && a.client != nil {
		for i, schema := range a.schemas {
			if schema.ID() == target.schema.ID() {
				a.pendingSQLDefinition = &pendingSQLDefinition{tab: t, version: t.state.Buffer.Version(), offset: offset, schemaID: schema.ID()}
				a.loadSchema(i)
				return
			}
		}
	}
}

func (a *App) finishSQLDefinition(schemaID string, err error) {
	pending := a.pendingSQLDefinition
	if pending == nil || pending.schemaID != schemaID {
		return
	}
	a.completeSQLDefinition(pending, err)
}

func (a *App) finishSQLTableLookup(tableID string, err error) {
	if pending := a.pendingSQLDefinition; pending != nil && pending.lookupID == tableID {
		a.completeSQLDefinition(pending, err)
	}
}

func (a *App) completeSQLDefinition(pending *pendingSQLDefinition, err error) {
	a.pendingSQLDefinition = nil
	if a.currentEditor() != pending.tab || pending.tab.state.Buffer.Version() != pending.version ||
		a.connectionWorkspace != nil && a.connectionWorkspace.active != a {
		return
	}
	if err == nil {
		if target, ok := a.editorDefinitionAt(pending.tab, pending.offset); ok && target.table.Name != "" {
			a.revealSQLTable(target.table)
			return
		}
		a.status = "Table or view was not found in the explorer catalog"
	} else {
		a.status = "Could not load the table or view for navigation"
	}
}

func (a *App) revealSQLTable(table database.Table) {
	a.activateConnection()
	a.hideExplorer = false
	a.filter = ""
	a.clearSchemaSearch()
	a.searchDisclosure = explorerSearchDisclosure{}
	if a.treeClosed == nil {
		a.treeClosed = map[string]bool{}
	}
	a.treeClosed["connection"] = false
	schema := database.Schema{Project: table.Project, Name: table.Schema}
	a.treeClosed["schema:"+schema.ID()] = false
	switch a.explorerEngine() {
	case database.BigQuery:
		a.treeClosed["project:"+table.Project] = false
	case database.PostgreSQL:
		name := a.explorerCatalog.Database
		if name == "" {
			name = a.client.Scope()
		}
		a.treeClosed["database:"+name] = false
	default:
		a.treeClosed["catalog-databases"] = false
	}
	a.treeClosed["group:"+schema.ID()+":"+tableGroup(table)] = false
	a.selectedTree = "table:" + table.ID()
	a.revealExplorerRow = a.selectedTree
	a.inspectTable(table)
}

func bigQueryLookupTable(table database.Table, meta database.TableMetadata) database.Table {
	table.Kind, table.Partition, table.Clustering = meta.Kind, meta.Partition, meta.Clustering
	return table
}

func definitionHint(target sqlDefinitionTarget) string {
	key := "Ctrl"
	if ui.Cmd != ui.Ctrl {
		key = "Cmd"
	}
	action := "select in Database Explorer"
	if target.offset >= 0 {
		action = "go to definition"
	} else if target.table.Name == "" && target.schema.Name != "" {
		action = "look up in Database Explorer"
	}
	return key + "+click to " + action
}
