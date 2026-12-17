package app

import (
	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

type sqlDefinitionTarget struct {
	start, end int
	offset     int // Byte offset of a local definition, or -1 for a catalog object.
	table      database.Table
	schema     database.Schema // An unloaded schema for an explicit table path.
}

type pendingSQLDefinition struct {
	tab      *queryTab
	version  uint64
	offset   int
	schemaID string
}

type sqlDefinitionCue struct {
	start, end int
	version    uint64
	x, y       float32
}

func (target *sqlDefinitionTarget) resolveTable(inference *sqlInference, path []string) bool {
	if table, ok := inference.table(path); ok {
		target.table = table
		return true
	}
	if len(path) < 2 || len(path) > 3 {
		return false
	}
	var match database.Schema
	for _, schema := range inference.schemas {
		if inference.name(schema.Name) != inference.name(path[len(path)-2]) ||
			len(path) == 3 && inference.name(schema.Project) != inference.name(path[0]) {
			continue
		}
		if match.Name != "" {
			return false
		}
		match = schema
	}
	if match.Name == "" || match.Loaded {
		return false
	}
	target.schema = match
	return true
}

func sqlDefinitionAt(sql string, offset int, engine database.Engine, adobe bool, schemas []database.Schema) (sqlDefinitionTarget, bool) {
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
		found := target.resolveTable(inference, source.path)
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
			found := target.resolveTable(inference, match.path)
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
	target, ok := sqlDefinitionAt(t.state.Buffer.String(), offset, t.engine, a.client.Settings().IsAdobeQueryService(), a.schemas)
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
	a.explorerSearch = explorerSchemaSearch{}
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

func definitionHint(target sqlDefinitionTarget) string {
	key := "Ctrl"
	if ui.Cmd != ui.Ctrl {
		key = "Cmd"
	}
	action := "select in Database Explorer"
	if target.offset >= 0 {
		action = "go to definition"
	} else if target.schema.Name != "" {
		action = "look up in Database Explorer"
	}
	return key + "+click to " + action
}
