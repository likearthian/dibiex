package app

import (
	"fmt"
	"strings"

	"dibiex/internal/database"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type sqlHoverSpanKind uint8

const (
	hoverSpanIdent sqlHoverSpanKind = iota
	hoverSpanKeyword
	hoverSpanFunction
	hoverSpanType
	hoverSpanParam
	hoverSpanPunct
)

type sqlHoverSpan struct {
	kind sqlHoverSpanKind
	text string
}

type sqlHover struct {
	start      int
	end        int
	text       string
	spans      []sqlHoverSpan
	meta       string
	body       string
	definition string
}

func (a *App) hoverSQL(t *queryTab, r editor.HoverRequest) (sqlDefinitionTarget, bool) {
	if a.closed || t.state.Buffer.Version() != r.Version {
		return sqlDefinitionTarget{}, false
	}
	engine := t.engine
	if a.client != nil {
		engine = a.client.Engine()
	}
	adobe := a.client != nil && a.client.Settings().IsAdobeQueryService()
	hover := sqlHoverAt(t.state.Buffer.String(), r.Offset, engine, adobe, a.schemas, a.metadata)
	target, ok := a.editorDefinitionAt(t, r.Offset)
	if ok && target.lookup.Name != "" {
		id := target.lookup.ID()
		if target.table.Name == "" && a.metadataErrors[id] == "" && len(a.metadataLoading) < 4 {
			a.loadTableMetadata(target.lookup)
		}
		t.state.ShowHover(target.start, target.end, "", func(c *ui.Context) {
			if meta, found := a.metadata[id]; found {
				table := bigQueryLookupTable(target.lookup, meta)
				card := buildTableHover(target.start, target.end, table, meta)
				card.definition = definitionHint(sqlDefinitionTarget{offset: -1, table: table})
				hoverCardView(c, card)
				return
			}
			body := "Loading table metadata…"
			if a.metadataErrors[id] != "" {
				body = "Table metadata unavailable"
			} else if !a.metadataLoading[id] {
				body = ""
			}
			hoverCardView(c, &sqlHover{
				spans: []sqlHoverSpan{{hoverSpanIdent, target.lookup.Label()}}, body: body, definition: definitionHint(target),
			})
		})
		return target, true
	}
	if ok {
		if hover == nil {
			hover = &sqlHover{}
		}
		hover.start, hover.end = target.start, target.end
		hover.definition = definitionHint(target)
	}
	if hover != nil {
		t.state.ShowHover(hover.start, hover.end, "", func(c *ui.Context) {
			hoverCardView(c, hover)
		})
	}
	return target, ok
}

func hoverSpanColor(kind sqlHoverSpanKind, k palette, dark bool) ui.Color {
	switch kind {
	case hoverSpanKeyword:
		if dark {
			return ui.Hex("#cf8e6d")
		}
		return ui.Hex("#0033b3")
	case hoverSpanFunction:
		if dark {
			return ui.Hex("#56a8f5")
		}
		return ui.Hex("#00627a")
	case hoverSpanType:
		if dark {
			return ui.Hex("#2aacb8")
		}
		return ui.Hex("#067d17")
	case hoverSpanParam:
		if dark {
			return ui.Hex("#c77dbb")
		}
		return ui.Hex("#871094")
	case hoverSpanPunct:
		return k.muted
	default:
		return k.text
	}
}

func hoverCardView(c *ui.Context, h *sqlHover) {
	k := paletteOf(c)
	dark := c.Theme().Dark
	ui.Column(c.Key("sql-hover-card")).Gap(4).MaxWidth(480).Children(func() {
		if len(h.spans) > 0 {
			ui.Row(c.Key("sql-hover-code")).Wrap().AlignItems(ui.Center).Children(func() {
				for _, sp := range h.spans {
					if sp.text == " " {
						ui.Box(c).Width(6)
						continue
					}
					weight := 400
					if sp.kind == hoverSpanFunction || sp.kind == hoverSpanKeyword {
						weight = 600
					}
					ui.Text(c, sp.text).Font("JetBrains Mono").FontSize(12).FontWeight(weight).TextColor(hoverSpanColor(sp.kind, k, dark))
				}
			})
		}
		if h.meta != "" {
			ui.Text(c, h.meta).FontSize(11).TextColor(k.muted)
		}
		if h.body != "" {
			ui.Text(c, h.body).FontSize(12).TextColor(k.text)
		}
		if h.definition != "" {
			color := k.muted
			if c.Modifiers() == ui.Cmd {
				color = k.accent
			}
			ui.Text(c, h.definition).FontSize(11).FontWeight(600).TextColor(color)
		}
	})
}

func sqlHoverAt(sql string, offset int, engine database.Engine, adobe bool, schemas []database.Schema, metadata map[string]database.TableMetadata) *sqlHover {
	if len(sql) > completionSQLLimit || offset < 0 || offset >= len(sql) {
		return nil
	}
	lo, hi := statementRange(sql, offset, engine)
	tokens, _ := sqlEditorTokens(sql[lo:hi], engine, true)
	if len(tokens) == 0 || len(tokens) > 32768 {
		return nil
	}
	relOffset := offset - lo
	idx := -1
	for i, tok := range tokens {
		if relOffset >= tok.start && relOffset < tok.end {
			idx = i
			break
		}
	}
	if idx < 0 || !tokens[idx].identifier {
		return nil
	}
	tok := tokens[idx]
	start, end := lo+tok.start, lo+tok.end
	dialect := sqlDialectFor(engine, adobe)

	// A namespaced BigQuery call can be hovered on either identifier.
	callEnd := idx
	if dialect == sqlDialectBigQuery && idx+2 < len(tokens) && tokens[idx+1].text == "." {
		callEnd = idx + 2
	}
	upper, callStart := functionNameAt(tokens, callEnd, dialect)
	parenthesized := callEnd+1 < len(tokens) && tokens[callEnd+1].text == "("
	bare := false
	if dialect == sqlDialectBigQuery {
		switch upper {
		case "CURRENT_DATE", "CURRENT_DATETIME", "CURRENT_TIME", "CURRENT_TIMESTAMP":
			bare = callEnd == idx
		}
	}
	if upper != "" && callStart <= idx && (parenthesized || bare) {
		start, end := lo+tokens[callStart].start, lo+tokens[callEnd].end
		if sig, ok := sqlFunctionCatalog[dialect][upper]; ok && (!sig.subscript || startsArraySubscript(tokens[:callStart])) {
			spans := functionHoverSpans(sig)
			label := fmt.Sprintf("%s function", dialect)
			if sig.subscript {
				label = "BigQuery array subscript"
			}
			display := sig.label() + "\n" + label
			if sig.description != "" {
				display = fmt.Sprintf("%s\n%s\n(%s)", sig.label(), sig.description, label)
			}
			return &sqlHover{
				start: start,
				end:   end,
				text:  display,
				spans: spans,
				meta:  label,
				body:  sig.description,
			}
		}
		_, funcs := completionWords(dialect)
		label := fmt.Sprintf("%s function", dialect)
		known := dialect != sqlDialectBigQuery && strings.Contains(" "+funcs+" ", " "+upper+" ")
		if dialect == sqlDialectSparkSQL {
			// Adobe Query Service adds sessionization functions to Spark SQL.
			switch upper {
			case "SESS_TIMEOUT", "SESS_START", "SESS_END":
				known = true
				label = "Adobe Query Service function"
			}
		}
		if known {
			return &sqlHover{
				start: start,
				end:   end,
				text:  fmt.Sprintf("%s(...)\n%s", upper, label),
				spans: []sqlHoverSpan{
					{hoverSpanFunction, upper},
					{hoverSpanPunct, "("},
					{hoverSpanParam, "..."},
					{hoverSpanPunct, ")"},
				},
				meta: label,
			}
		}
	}

	// Build dotted qualifier path preceding tokens[idx], skipping balanced [...] array subscripts.
	var qualifier []string
	if idx > 0 && tokens[idx-1].text == "." {
		for i := idx - 2; i >= 0; {
			for i >= 0 && tokens[i].text == "]" {
				depth := 1
				i--
				for i >= 0 && depth > 0 {
					if tokens[i].text == "]" {
						depth++
					} else if tokens[i].text == "[" {
						depth--
					}
					i--
				}
				if depth != 0 {
					i = -1
					break
				}
			}
			if i < 0 || !tokens[i].identifier {
				break
			}
			qualifier = append([]string{tokens[i].text}, qualifier...)
			if i == 0 || tokens[i-1].text != "." {
				break
			}
			i -= 2
		}
	}

	// Build a lightweight completionContext at this token to reuse scope/inference.
	ctx := completionContext{
		start:     start,
		caret:     tok.start,
		qualifier: qualifier,
		statement: tokens,
		adobe:     adobe,
	}
	scope, inference := inferCompletionScope(ctx, engine, schemas, metadata)
	if alias, ok := scope.aliasAt(tokens, idx); ok {
		preview := alias.preview(sql[lo:hi])
		return &sqlHover{
			start: start, end: end,
			text:  fmt.Sprintf("%s %s → %s", alias.kind, alias.name.text, preview),
			spans: []sqlHoverSpan{{hoverSpanKeyword, alias.kind}, {hoverSpanPunct, " "}, {hoverSpanIdent, alias.name.text}},
			body:  preview,
		}
	}

	// 2. Qualified column / struct / array-of-struct field.
	if len(qualifier) > 0 && scope != nil {
		cols, found := scope.qualified(qualifier)
		if !found {
			cols = inference.physical(qualifier)
		}
		if col, count := inference.matchColumn(cols, tok.text); count == 1 {
			return buildColumnHover(start, end, col, strings.Join(qualifier, "."), engine, adobe)
		}
	}

	// 3. Schema / Table / View object match.
	fullPath := append(append([]string(nil), qualifier...), tok.text)
	if engine == database.BigQuery && tok.quoted && len(fullPath) == 1 {
		// BigQuery also accepts the whole table path as one backtick token.
		if path := strings.Split(tok.text, "."); len(path) == 2 || len(path) == 3 {
			fullPath = path
		}
	}
	if tbl, ok := findHoverTable(fullPath, schemas); ok {
		return buildTableHover(start, end, tbl, metadata[tbl.ID()])
	}
	if len(qualifier) == 0 {
		for _, s := range schemas {
			if strings.EqualFold(s.Name, tok.text) {
				kind := "schema"
				label := s.Name
				if s.Project != "" {
					kind = "dataset"
					label = s.Project + "." + s.Name
				}
				meta := ""
				text := fmt.Sprintf("%s %s", kind, label)
				if s.Loaded {
					meta = fmt.Sprintf("%d objects", len(s.Tables))
					text += "\n" + meta
				}
				return &sqlHover{
					start: start,
					end:   end,
					text:  text,
					spans: []sqlHoverSpan{{hoverSpanKeyword, kind}, {hoverSpanPunct, " "}, {hoverSpanIdent, label}},
					meta:  meta,
				}
			}
		}
	}

	// 4. Unqualified CTE, relation alias, or visible column.
	if len(qualifier) == 0 && scope != nil {
		nameKey := inference.name(tok.text)
		for current := scope; current != nil; current = current.parent {
			if cte := current.ctes[nameKey]; cte != nil {
				return &sqlHover{
					start: start,
					end:   end,
					text:  fmt.Sprintf("CTE %s", cte.name),
					spans: []sqlHoverSpan{{hoverSpanKeyword, "CTE"}, {hoverSpanPunct, " "}, {hoverSpanIdent, cte.name}},
				}
			}
		}
		if col, count := inference.matchColumn(scope.visibleColumns(), tok.text); count == 1 {
			return buildColumnHover(start, end, col, "", engine, adobe)
		}
	}

	return nil
}

func functionHoverSpans(sig sqlFunctionSignature) []sqlHoverSpan {
	spans := []sqlHoverSpan{
		{hoverSpanFunction, sig.name},
		{hoverSpanPunct, "("},
	}
	sep := sig.separator
	if sep == "" {
		sep = ", "
	}
	for i, param := range sig.params {
		if i > 0 {
			if strings.TrimSpace(sep) == "AS" {
				spans = append(spans, sqlHoverSpan{hoverSpanPunct, " "}, sqlHoverSpan{hoverSpanKeyword, "AS"}, sqlHoverSpan{hoverSpanPunct, " "})
			} else {
				spans = append(spans, sqlHoverSpan{hoverSpanPunct, sep})
			}
		}
		spans = append(spans, sqlHoverSpan{hoverSpanParam, param})
	}
	spans = append(spans, sqlHoverSpan{hoverSpanPunct, ")"})
	return spans
}

func findHoverTable(path []string, schemas []database.Schema) (database.Table, bool) {
	if len(path) == 0 {
		return database.Table{}, false
	}
	var match database.Table
	count := 0
	for _, s := range schemas {
		for _, tbl := range s.Tables {
			if !strings.EqualFold(tbl.Name, path[len(path)-1]) {
				continue
			}
			if len(path) >= 2 && !strings.EqualFold(s.Name, path[len(path)-2]) {
				continue
			}
			if len(path) >= 3 && !strings.EqualFold(s.Project, path[len(path)-3]) {
				continue
			}
			match = tbl
			count++
		}
	}
	return match, count == 1
}

func buildTableHover(start, end int, tbl database.Table, meta database.TableMetadata) *sqlHover {
	kind := tbl.Kind
	if kind == "" {
		kind = "table"
	}
	label := tbl.Label()
	text := fmt.Sprintf("%s %s", kind, label)
	metaLine := ""
	if len(meta.Columns) > 0 {
		metaLine = fmt.Sprintf("%d columns", len(meta.Columns))
		text += "\n" + metaLine
	}
	return &sqlHover{
		start: start,
		end:   end,
		text:  text,
		spans: []sqlHoverSpan{{hoverSpanKeyword, kind}, {hoverSpanPunct, " "}, {hoverSpanIdent, label}},
		meta:  metaLine,
	}
}

func buildColumnHover(start, end int, col database.Column, qualifier string, engine database.Engine, adobe bool) *sqlHover {
	typeName := col.Type
	if adobe && col.SparkType != nil {
		typeName = formatSparkTypeSummary(col.SparkType, 0)
	} else if engine == database.BigQuery && len(col.Fields) > 0 {
		typeName = formatBigQueryRecordSummary(col)
	}
	name := col.Name
	if qualifier != "" {
		name = qualifier + "." + col.Name
	}
	spans := []sqlHoverSpan{{hoverSpanIdent, name}}
	var parts []string
	if typeName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", name, typeName))
		spans = append(spans, sqlHoverSpan{hoverSpanPunct, ": "}, sqlHoverSpan{hoverSpanType, typeName})
	} else {
		parts = append(parts, name)
	}
	var attrs []string
	if col.PrimaryKey {
		attrs = append(attrs, "PK")
	}
	if !adobe && col.Nullable != "" {
		attrs = append(attrs, col.Nullable)
	}
	metaLine := strings.Join(attrs, " · ")
	if metaLine != "" {
		parts = append(parts, metaLine)
	}
	if col.Description != "" {
		parts = append(parts, col.Description)
	}
	return &sqlHover{
		start: start,
		end:   end,
		text:  strings.Join(parts, "\n"),
		spans: spans,
		meta:  metaLine,
		body:  col.Description,
	}
}

func formatBigQueryRecordSummary(col database.Column) string {
	limit := min(len(col.Fields), 5)
	fields := make([]string, 0, limit+1)
	for _, field := range col.Fields[:limit] {
		fields = append(fields, field.Name+": "+field.Type)
	}
	if len(col.Fields) > limit {
		fields = append(fields, fmt.Sprintf("... (+%d)", len(col.Fields)-limit))
	}
	record := "RECORD<" + strings.Join(fields, ", ") + ">"
	if strings.HasPrefix(col.Type, "ARRAY<") {
		return "ARRAY<" + record + ">"
	}
	return record
}

func formatSparkTypeSummary(node *database.Property, depth int) string {
	if node == nil {
		return ""
	}
	if depth >= 2 || len(node.Children) == 0 {
		return node.Value
	}
	switch strings.ToLower(node.Value) {
	case "array":
		return "array<" + formatSparkTypeSummary(&node.Children[0], depth+1) + ">"
	case "map":
		if len(node.Children) == 2 {
			return "map<" + formatSparkTypeSummary(&node.Children[0], depth+1) + ", " + formatSparkTypeSummary(&node.Children[1], depth+1) + ">"
		}
	case "struct":
		limit := min(len(node.Children), 5)
		fields := make([]string, 0, limit+1)
		for i := 0; i < limit; i++ {
			fields = append(fields, node.Children[i].Name+": "+node.Children[i].Value)
		}
		if len(node.Children) > limit {
			fields = append(fields, fmt.Sprintf("... (+%d)", len(node.Children)-limit))
		}
		return "struct<" + strings.Join(fields, ", ") + ">"
	}
	return node.Value
}
