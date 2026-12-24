package app

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func completionFixture() ([]database.Schema, map[string]database.TableMetadata) {
	users := database.Table{Schema: "public", Name: "users", Kind: "table"}
	orders := database.Table{Schema: "public", Name: "orders", Kind: "table"}
	return []database.Schema{{Name: "public", Loaded: true, Tables: []database.Table{users, orders}}}, map[string]database.TableMetadata{
		users.ID():  {Columns: []database.Column{{Name: "id", Type: "integer"}, {Name: "display name", Type: "text"}, {Name: "étiquette", Type: "text"}}},
		orders.ID(): {Columns: []database.Column{{Name: "order_id", Type: "integer"}}},
	}
}

func completionsAt(sql string, engine database.Engine, schemas []database.Schema, metadata map[string]database.TableMetadata) ([]editor.Completion, []database.Table) {
	offset := strings.IndexByte(sql, '|')
	sql = strings.Replace(sql, "|", "", 1)
	return sqlCompletions(sqlCompletionContext(sql, offset, engine), engine, schemas, metadata)
}

func TestBigQueryFunctionCatalogEditorCoverage(t *testing.T) {
	for _, name := range bigQueryFunctionNames {
		label := name
		if _, member, qualified := strings.Cut(name, "."); qualified {
			label = member
		}
		prefix, suffix := "SELECT ", "()"
		if sqlFunctionCatalog[sqlDialectBigQuery][name].subscript {
			prefix, suffix = "SELECT items[", "(0)]"
		}
		items, _ := completionsAt(prefix+strings.ToLower(name)+"|", database.BigQuery, nil, nil)
		found := false
		for _, item := range items {
			if item.Label == label && item.Kind == editor.CompletionFunction && item.Insert == label {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing function completion for %s", name)
		}
		sql := prefix + strings.ToLower(name) + suffix
		hover := sqlHoverAt(sql, len(prefix), database.BigQuery, false, nil, nil)
		if hover == nil || !strings.HasPrefix(hover.text, name+"(") {
			t.Errorf("%s hover = %+v", name, hover)
		}
	}
	items, _ := completionsAt("SELECT items[SAFE_OFF|]", database.BigQuery, nil, nil)
	if item := findCompletion(items, "SAFE_OFFSET"); item == nil || item.Detail != "SAFE_OFFSET(index)" {
		t.Errorf("SAFE_OFFSET completion = %+v", item)
	}
	items, _ = completionsAt("SELECT SAFE_OFF|", database.BigQuery, nil, nil)
	if item := findCompletion(items, "SAFE_OFFSET"); item != nil {
		t.Errorf("SAFE_OFFSET completion outside a subscript = %+v", item)
	}
	items, _ = completionsAt("SELECT * FROM ML.Pre|", database.BigQuery, nil, nil)
	if item := findCompletion(items, "PREDICT"); item == nil || !strings.HasPrefix(item.Detail, "ML.PREDICT(") {
		t.Errorf("table function completion = %+v", item)
	}
	sql := "SELECT NET.IP_TRUNC(ip, 24)"
	if hover := sqlHoverAt(sql, len("SELECT NET.IP_"), database.BigQuery, false, nil, nil); hover == nil || hover.start != len("SELECT ") {
		t.Errorf("qualified member hover = %+v", hover)
	}
}

func findCompletion(items []editor.Completion, label string) *editor.Completion {
	for i := range items {
		if items[i].Label == label {
			return &items[i]
		}
	}
	return nil
}

func TestAdobeStructCompletion(t *testing.T) {
	events := database.Table{Name: "ioh_buy_intent_event_dataset", Kind: "table"}
	other := database.Table{Name: "other_events", Kind: "table"}
	schemas := []database.Schema{{Loaded: true, Tables: []database.Table{events, other}}}
	tenant := database.Column{Name: "_ptindosattbk", Type: "81", SparkType: &database.Property{Value: "struct", Children: []database.Property{
		{Name: "buyIntent", Value: "struct", Children: []database.Property{
			{Name: "offerType", Value: "string"},
			{Name: "transactionId", Value: "bigint"},
			{Name: "order", Value: "struct", Children: []database.Property{{Name: "price", Value: "decimal(10,2)"}}},
			{Name: "30_day_value", Value: "bigint"},
		}},
		{Name: "iohIdentities", Value: "map", Children: []database.Property{{Name: "Value", Value: "string"}}},
		{Name: "offerRequest", Value: "array", Children: []database.Property{{Name: "Element", Value: "struct", Children: []database.Property{
			{Name: "offerId", Value: "string"},
			{Name: "meta", Value: "struct", Children: []database.Property{{Name: "source", Value: "string"}}},
		}}}},
		{Name: "tags", Value: "array", Children: []database.Property{{Name: "Element", Value: "string"}}},
	}}}
	eventMeta := database.TableMetadata{Columns: []database.Column{tenant}}
	for _, tc := range []struct {
		sql, label, insert, detail string
		wantMissing                string
		otherColumns               []database.Column
		nonAdobe                   bool
	}{
		{sql: "SELECT _ptindosattbk.| FROM ioh_buy_intent_event_dataset", label: "buyIntent", insert: "buyIntent", detail: "struct"},
		{sql: "SELECT _ptindosattbk.buyIntent.tra| FROM ioh_buy_intent_event_dataset", label: "transactionId", insert: "transactionId", detail: "bigint"},
		{sql: "SELECT e._ptindosattbk.buyIntent.| FROM ioh_buy_intent_event_dataset e", label: "offerType", insert: "offerType", detail: "string"},
		{sql: "SELECT e._ptindosattbk.buyIntent.or| FROM ioh_buy_intent_event_dataset e", label: "order", insert: "`order`", detail: "struct"},
		{sql: "SELECT e._ptindosattbk.buyIntent.| FROM ioh_buy_intent_event_dataset e", label: "30_day_value", insert: "`30_day_value`", detail: "bigint"},
		{sql: "SELECT e._ptindosattbk.buyIntent.`order`.| FROM ioh_buy_intent_event_dataset e", label: "price", insert: "price", detail: "decimal(10,2)"},
		{sql: "WITH x AS (SELECT _ptindosattbk.buyIntent AS intent FROM ioh_buy_intent_event_dataset) SELECT x.intent.| FROM x", label: "offerType", insert: "offerType", detail: "string"},
		{sql: "SELECT _ptindosattbk.iohIdentities.| FROM ioh_buy_intent_event_dataset"},
		{sql: "SELECT _ptindosattbk.offerRequest.| FROM ioh_buy_intent_event_dataset", label: "offerId", insert: "offerId", detail: "string"},
		{sql: "SELECT _ptindosattbk.offerRequest[0].| FROM ioh_buy_intent_event_dataset", label: "offerId", insert: "offerId", detail: "string"},
		{sql: "SELECT _ptindosattbk.offerRequest.meta.| FROM ioh_buy_intent_event_dataset", label: "source", insert: "source", detail: "string"},
		{sql: "SELECT e._ptindosattbk.offerRequest[0].meta.| FROM ioh_buy_intent_event_dataset e", label: "source", insert: "source", detail: "string"},
		{sql: "SELECT _ptindosattbk.tags.| FROM ioh_buy_intent_event_dataset"},
		{sql: "SELECT _ptindosattbk.| FROM ioh_buy_intent_event_dataset e CROSS JOIN other_events o", otherColumns: []database.Column{tenant}},
		{sql: "SELECT _ptindosattbk.| FROM ioh_buy_intent_event_dataset e CROSS JOIN other_events o", wantMissing: other.Name},
		{sql: "SELECT e._ptindosattbk.| FROM ioh_buy_intent_event_dataset e CROSS JOIN other_events o", label: "buyIntent", insert: "buyIntent", detail: "struct"},
		{sql: "SELECT o._ptindosattbk.buyIntent.| FROM other_events o", wantMissing: other.Name},
		{sql: "SELECT e._ptindosattbk.| FROM ioh_buy_intent_event_dataset e", nonAdobe: true},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			meta := map[string]database.TableMetadata{events.ID(): eventMeta}
			if tc.otherColumns != nil {
				meta[other.ID()] = database.TableMetadata{Columns: tc.otherColumns}
			}
			offset := strings.IndexByte(tc.sql, '|')
			ctx := sqlCompletionContext(strings.Replace(tc.sql, "|", "", 1), offset, database.PostgreSQL)
			ctx.adobe = !tc.nonAdobe
			items, missing := sqlCompletions(ctx, database.PostgreSQL, schemas, meta)
			if tc.label == "" {
				if len(items) != 0 {
					t.Fatalf("unexpected completions: %+v", items)
				}
			} else if got := findCompletion(items, tc.label); got == nil || got.Insert != tc.insert || got.Detail != tc.detail {
				t.Fatalf("wanted %q -> %q (%s); got %+v", tc.label, tc.insert, tc.detail, items)
			}
			if tc.wantMissing == "" && len(missing) != 0 || tc.wantMissing != "" && (len(missing) != 1 || missing[0].Name != tc.wantMissing) {
				t.Fatalf("wanted missing table %q; got %+v", tc.wantMissing, missing)
			}
		})
	}
}

func TestSQLCompletionContext(t *testing.T) {
	schemas, metadata := completionFixture()
	for _, tc := range []struct{ sql, want, insert, absent string }{
		{"sel|", "SELECT", "SELECT", ""},
		{"SELECT * FROM us|", "users", `public.users`, "id"},
		{"SELECT * FROM public.us|", "users", `users`, "COUNT"},
		{"SELECT users.|", "id", `id`, "order_id"},
		{"SELECT u.| FROM public.users AS u", "id", `id`, "order_id"},
		{"SELECT u.di| FROM users u JOIN orders o ON u.id=o.order_id", "display name", `"display name"`, "order_id"},
		{"SELECT o.| FROM users u JOIN orders o ON u.id=o.order_id", "order_id", `order_id`, "display name"},
		{"SELECT | FROM users", "display name", `"display name"`, "order_id"},
		{"SELECT * FROM users WHERE u.|", "", "", "order_id"},
		{"SELECT * FROM users, ord|", "orders", `public.orders`, "id"},
		{"SELECT id FROM orders; SELECT u.| FROM users u", "id", `id`, "order_id"},
		{"SELECT \"public\".\"users\".|", "id", `id`, "order_id"},
		{"SELECT u.é| FROM users u", "étiquette", `"étiquette"`, "id"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			items, missing := completionsAt(tc.sql, database.PostgreSQL, schemas, metadata)
			if len(missing) != 0 {
				t.Fatalf("unexpected missing metadata: %v", missing)
			}
			if tc.want != "" {
				got := findCompletion(items, tc.want)
				if got == nil || got.Insert != tc.insert {
					t.Fatalf("wanted %s -> %s; got %+v", tc.want, tc.insert, items)
				}
			}
			if tc.absent != "" && findCompletion(items, tc.absent) != nil {
				t.Fatalf("unexpected %s", tc.absent)
			}
		})
	}
}

func TestSQLCompletionIgnoresLiteralsAndComments(t *testing.T) {
	for _, tc := range []struct {
		sql    string
		engine database.Engine
	}{
		{"SELECT 'sel|", database.SQLite},
		{"SELECT 'it''s sel|", database.PostgreSQL},
		{"SELECT E'it\\'s sel|", database.PostgreSQL},
		{"-- sel|", database.PostgreSQL},
		{"SELECT 1 /* outer /* nested */ sel|", database.PostgreSQL},
		{"DO $body$ SELECT sel|", database.PostgreSQL},
		{"SELECT '''text\nsel|", database.BigQuery},
		{"# sel|", database.BigQuery},
		{"SELECT \"sel|", database.PostgreSQL},
		{"SELECT [sel|", database.SQLite},
		{"SELECT 'it\\'s sel|", database.MySQL},
		{"SELECT \"sel|", database.MySQL},
		{"# sel|", database.MySQL},
	} {
		items, missing := completionsAt(tc.sql, tc.engine, nil, nil)
		if len(items) != 0 || len(missing) != 0 {
			t.Fatalf("completions inside %q: %+v", tc.sql, items)
		}
	}
	for _, sql := range []string{"SELECT ';'; -- ignored\nsel|", "/* comment */ sel|", "SELECT $$FROM fake$$; sel|"} {
		items, _ := completionsAt(sql, database.PostgreSQL, nil, nil)
		if findCompletion(items, "SELECT") == nil {
			t.Fatalf("missing keyword after closed literal/comment: %q", sql)
		}
	}
}

func TestSQLCompletionDialectsAndBounds(t *testing.T) {
	for _, tc := range []struct {
		engine       database.Engine
		adobe        bool
		word, absent string
	}{
		{database.SQLite, false, "PRAGMA", "ILIKE"},
		{database.PostgreSQL, false, "ILIKE", "QUALIFY"},
		{database.PostgreSQL, false, "JSONB_AGG", "COLLECT_LIST"},
		{database.PostgreSQL, true, "RLIKE", "JSONB_AGG"},
		{database.PostgreSQL, true, "TRANSFORM", "GENERATE_SERIES"},
		{database.PostgreSQL, true, "COLLECT_LIST", "JSONB_BUILD_OBJECT"},
		{database.PostgreSQL, true, "FROM_UTC_TIMESTAMP", "JSONB_AGG"},
		{database.PostgreSQL, true, "XXHASH64", "GENERATE_SERIES"},
		{database.MySQL, false, "AUTO_INCREMENT", "QUALIFY"},
		{database.BigQuery, false, "QUALIFY", "PRAGMA"},
	} {
		ctx := sqlCompletionContext("", 0, tc.engine)
		ctx.adobe = tc.adobe
		items, _ := sqlCompletions(ctx, tc.engine, nil, nil)
		if findCompletion(items, tc.word) == nil || findCompletion(items, tc.absent) != nil {
			t.Fatalf("wrong dialect %s (adobe=%v): %v", tc.engine, tc.adobe, items)
		}
	}
	schema := database.Schema{Name: "public", Loaded: true}
	for i := 0; i < completionLimit*2; i++ {
		schema.Tables = append(schema.Tables, database.Table{Schema: "public", Name: fmt.Sprintf("table_%04d", i)})
	}
	items, _ := completionsAt("SELECT * FROM |", database.PostgreSQL, []database.Schema{schema}, nil)
	if len(items) > completionLimit {
		t.Fatalf("unbounded candidates: %d", len(items))
	}
	items, _ = completionsAt("SELECT * FROM table_090|", database.PostgreSQL, []database.Schema{schema}, nil)
	if findCompletion(items, "table_0900") == nil {
		t.Fatal("limit excluded a matching table")
	}
	c := sqlCompletionContext(strings.Repeat("x", completionSQLLimit+1), 1, database.SQLite)
	if !c.blocked {
		t.Fatal("large SQL should not block the UI with analysis")
	}
}

func TestBigQueryWhereCompletionWithLargeCatalog(t *testing.T) {
	schema := database.Schema{Project: "my-project", Name: "analytics", Loaded: true}
	for i := range completionLimit {
		schema.Tables = append(schema.Tables, database.Table{
			Project: schema.Project, Schema: schema.Name, Name: fmt.Sprintf("where_%04d", i),
		})
	}
	sql := "SELECT * FROM `my-project.analytics.events`\nw|"
	items, _ := completionsAt(sql, database.BigQuery, []database.Schema{schema}, nil)
	where := findCompletion(items, "WHERE")
	if where == nil || where.Insert != "WHERE" || where.FilterText != "where" {
		t.Fatalf("WHERE should remain available when typing into a full completion list, got %v", where)
	}
	if len(items) != completionLimit {
		t.Fatalf("completion count = %d, want %d", len(items), completionLimit)
	}
}

func TestSQLCompletionMissingMetadataAndNestedFields(t *testing.T) {
	schemas, _ := completionFixture()
	_, missing := completionsAt("SELECT u.| FROM users u", database.PostgreSQL, schemas, nil)
	if len(missing) != 1 || missing[0].Name != "users" {
		t.Fatalf("unexpected metadata requests: %v", missing)
	}
	table := database.Table{Project: "my-project", Schema: "analytics", Name: "events"}
	schemas = []database.Schema{{Project: table.Project, Name: table.Schema, Loaded: true, Tables: []database.Table{table}}}
	metadata := map[string]database.TableMetadata{table.ID(): {Columns: []database.Column{{Name: "payload", Fields: []database.Column{{Name: "city", Type: "STRING"}}}}}}
	items, _ := completionsAt("SELECT e.payload.c| FROM `my-project.analytics.events` e", database.BigQuery, schemas, metadata)
	if got := findCompletion(items, "city"); got == nil || got.Insert != "`city`" {
		t.Fatalf("missing nested field: %+v", items)
	}
	items, _ = completionsAt("SELECT * FROM ev|", database.BigQuery, schemas, metadata)
	if got := findCompletion(items, "events"); got == nil || got.Insert != "`my-project.analytics.events`" {
		t.Fatalf("wrong BQ path: %+v", items)
	}
	if got := completionIdentifier("a\"b", database.SQLite); got != `"a""b"` {
		t.Fatalf("unsafe identifier: %s", got)
	}
}

func TestBigQueryRecordCompletionAndHover(t *testing.T) {
	table := database.Table{Project: "my-project", Schema: "analytics", Name: "events"}
	schemas := []database.Schema{{Project: table.Project, Name: table.Schema, Loaded: true, Tables: []database.Table{table}}}
	address := database.Column{Name: "address", Type: "RECORD", Fields: []database.Column{
		{Name: "city", Type: "STRING", Description: "City of residence"},
	}}
	metadata := map[string]database.TableMetadata{table.ID(): {Columns: []database.Column{
		{Name: "payload", Type: "RECORD", Fields: []database.Column{address}},
		{Name: "items", Type: "ARRAY<RECORD>", Fields: []database.Column{address}},
	}}}
	for _, query := range []string{
		"SELECT * FROM `my-project.analytics.events` WHERE payload.address.c|",
		"SELECT events.payload.address.c| FROM `my-project.analytics.events`",
		"SELECT e.payload.address.c| FROM `my-project.analytics.events` AS e",
		"SELECT items[SAFE_OFFSET(0)].address.c| FROM `my-project.analytics.events`",
	} {
		items, _ := completionsAt(query, database.BigQuery, schemas, metadata)
		if city := findCompletion(items, "city"); city == nil || city.Insert != "`city`" || city.Detail != "STRING" {
			t.Errorf("%s: missing typed city completion: %+v", query, items)
		}
		query = strings.Replace(query, "|", "ity", 1)
		hover := sqlHoverAt(query, strings.Index(query, "city"), database.BigQuery, false, schemas, metadata)
		if hover == nil || !strings.Contains(hover.text, "address.city: STRING") || hover.body != "City of residence" {
			t.Errorf("%s: missing field hover: %+v", query, hover)
		}
	}
	query := "SELECT payload.address FROM `my-project.analytics.events`"
	hover := sqlHoverAt(query, strings.Index(query, "address"), database.BigQuery, false, schemas, metadata)
	if hover == nil || !strings.Contains(hover.text, "payload.address: RECORD<city: STRING>") {
		t.Errorf("missing record summary: %+v", hover)
	}
	items, _ := completionsAt("SELECT payload.address.c| FROM `my-project.analytics.events` a CROSS JOIN `my-project.analytics.events` b", database.BigQuery, schemas, metadata)
	if findCompletion(items, "city") != nil {
		t.Error("ambiguous record resolved without a table alias")
	}
}

func TestSQLCompletionLazySchemaIsTargeted(t *testing.T) {
	schemas := []database.Schema{{Project: "other-project", Name: "analytics"}, {Project: "my-project", Name: "analytics"}, {Project: "my-project", Name: "unrelated"}}
	for _, sql := range []string{"SELECT * FROM my-project.analytics.|", "SELECT e.| FROM `my-project.analytics.events` e"} {
		// Project names with hyphens must be quoted in an identifier path.
		sql = strings.Replace(sql, "FROM my-project.analytics.", "FROM `my-project`.analytics.", 1)
		offset := strings.IndexByte(sql, '|')
		c := sqlCompletionContext(strings.Replace(sql, "|", "", 1), offset, database.BigQuery)
		s := completionMissingSchema(c, schemas)
		if s == nil || s.Project != "my-project" || s.Name != "analytics" {
			t.Fatalf("wrong targeted dataset for %q: %+v", sql, s)
		}
	}
	for _, sql := range []string{"sel|", "SELECT * FROM |", "SELECT * FROM unknown.|"} {
		offset := strings.IndexByte(sql, '|')
		c := sqlCompletionContext(strings.Replace(sql, "|", "", 1), offset, database.BigQuery)
		if s := completionMissingSchema(c, schemas); s != nil {
			t.Fatalf("unrequested discovery for %q: %+v", sql, s)
		}
	}
}

func TestSQLCompletionStaleRequests(t *testing.T) {
	a := &App{}
	a.addQuery("SELECT u.")
	tab := a.currentEditor()
	tab.state.Select(len("SELECT u."), len("SELECT u."))
	r := editor.CompletionRequest{Offset: len("SELECT u."), Version: tab.state.Buffer.Version()}
	if !a.completionCurrent(tab, r, tab.completionID) {
		t.Fatal("current request rejected")
	}
	ctx, cancel := context.WithCancel(context.Background())
	tab.completionCancel = cancel
	id := tab.completionID
	tab.cancelCompletion()
	if ctx.Err() == nil || a.completionCurrent(tab, r, id) {
		t.Fatal("cancellation failed")
	}
	id = tab.completionID
	tab.state.Buffer.Set("SELECT 2")
	if a.completionCurrent(tab, r, id) {
		t.Fatal("accepted edited buffer")
	}
	r.Version = tab.state.Buffer.Version()
	a.addQuery("other")
	if a.completionCurrent(tab, r, id) {
		t.Fatal("accepted inactive tab")
	}
}

func TestSQLSplitLineNativeEditor(t *testing.T) {
	a := &App{}
	a.addQuery("")
	tab := a.currentEditor()
	v := ui.NewTester(func(c *ui.Context) { a.sqlEditor(c) }, 800, 400)
	if err := v.Click("SQL query editor"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, want string }{
		{"    SELECT a,| \t b", "    SELECT a,\n      |b"},
		{"    SELECT a,|b", "    SELECT a,\n      |b"},
		{"SELECT|", "SELECT\n  |"},
		{"SELECT a| FROM t", "SELECT a\n|FROM t"},
		{"    SELECT a|", "    SELECT a\n    |"},
		{"    SELECT (|  )", "    SELECT (\n      |\n    )"},
	} {
		input := strings.Replace(tc.input, "|", "", 1)
		offset := strings.IndexByte(tc.input, '|')
		tab.state.Buffer.Reset(input)
		tab.state.Select(offset, offset)
		v.Key(0, ui.KeyEnter)
		want := strings.Replace(tc.want, "|", "", 1)
		caret := strings.IndexByte(tc.want, '|')
		if got := tab.state.Buffer.String(); got != want || tab.state.Cursor() != caret {
			t.Fatalf("split %q = %q at %d, want %q at %d", tc.input, got, tab.state.Cursor(), want, caret)
		}
		tab.state.Run(editor.Undo)
		if got := tab.state.Buffer.String(); got != input || tab.state.Cursor() != offset {
			t.Fatalf("undo = %q at %d, want %q at %d", got, tab.state.Cursor(), input, offset)
		}
	}
	tab.state.Buffer.Reset("sel  name")
	tab.state.Select(3, 3)
	tab.state.ShowCompletions(0, []editor.Completion{{Label: "SELECT"}})
	v.Key(0, ui.KeyEnter)
	if got := tab.state.Buffer.String(); got != "SELECT  name" {
		t.Fatalf("completion at a split position inserted %q", got)
	}
}

func TestSQLCompletionNativeEditor(t *testing.T) {
	a := &App{}
	a.addQuery("")
	tab := a.currentEditor()
	v := ui.NewTester(func(c *ui.Context) { a.sqlEditor(c) }, 800, 400)
	if err := v.Click("SQL query editor"); err != nil {
		t.Fatal(err)
	}
	v.Type("sel")
	if !v.HasText("SELECT") {
		t.Fatalf("native popup not shown: %v", v.Texts())
	}
	v.Key(0, ui.KeyEnter)
	if got := tab.state.Buffer.String(); got != "SELECT" {
		t.Fatalf("completion inserted %q", got)
	}
	tab.state.Run(editor.Undo)
	if got := tab.state.Buffer.String(); got != "sel" {
		t.Fatalf("undo did not restore typed prefix: %q", got)
	}
	v.Frame()
	tab.state.Run(editor.ShowCompletions)
	v.Frame()
	if !v.HasText("SELECT") {
		t.Fatal("explicit completion did not open popup")
	}
	v.Key(0, ui.KeyEscape)
	if v.HasText("SELECT") {
		t.Fatal("Escape did not dismiss popup")
	}
}

func TestSQLCompletionLateColumnsWhileTyping(t *testing.T) {
	schemas, metadata := completionFixture()
	a := &App{schemas: schemas}
	a.addQuery("SELECT  FROM public.users")
	tab := a.currentEditor()
	tab.engine = database.PostgreSQL
	v := ui.NewTester(func(c *ui.Context) {
		tab.state.OnCompletion = func(r editor.CompletionRequest) { a.completeSQL(tab, r) }
		editor.View(c, &tab.state).Grow(1)
	}, 800, 400)
	if err := v.Click("SQL query editor"); err != nil {
		t.Fatal(err)
	}
	tab.state.Select(7, 7)
	v.Frame()
	v.Type("d")
	input := tab.state.Buffer.String()
	r := editor.CompletionRequest{Offset: tab.state.Selection().Head, Version: tab.state.Buffer.Version()}
	id := tab.completionID
	if !v.HasText("DISTINCT") {
		t.Fatalf("expected provisional keyword list: %v", v.Texts())
	}
	v.Type("i")
	if tab.completionID != id {
		t.Fatal("test did not exercise MyGo's cached completion list")
	}
	if r.Version == tab.state.Buffer.Version() {
		t.Fatal("test did not advance the editor version")
	}
	// The worker finishes after the user has narrowed the same prefix.
	a.metadata = metadata
	a.refreshSQLCompletions(tab, input, r, id, database.PostgreSQL)
	v.Frame()
	if !v.HasText("display name") {
		t.Fatalf("late column missing: %v", v.Texts())
	}
	if err := v.Click("display name"); err != nil {
		t.Fatal(err)
	}
	if got := tab.state.Buffer.String(); got != `SELECT "display name" FROM public.users` {
		t.Fatalf("wrong replacement: %q", got)
	}
}

func TestSQLCompletionLateColumnsStayDismissed(t *testing.T) {
	for _, action := range []string{"escape", "changed SQL", "different tab"} {
		t.Run(action, func(t *testing.T) {
			schemas, metadata := completionFixture()
			a := &App{schemas: schemas}
			a.addQuery("SELECT di FROM public.users")
			tab := a.currentEditor()
			v := ui.NewTester(func(c *ui.Context) { a.sqlEditor(c) }, 800, 400)
			if err := v.Click("SQL query editor"); err != nil {
				t.Fatal(err)
			}
			tab.state.Select(9, 9)
			v.Frame()
			input := tab.state.Buffer.String()
			r := editor.CompletionRequest{Offset: 9, Version: tab.state.Buffer.Version()}
			id := tab.completionID
			switch action {
			case "escape":
				v.Key(0, ui.KeyEscape)
			case "changed SQL":
				tab.state.Buffer.Set("SELECT di FROM public.orders")
				tab.state.Select(9, 9)
				v.Frame()
			case "different tab":
				a.addQuery("SELECT 1")
				v.Frame()
			}
			a.metadata = metadata
			a.refreshSQLCompletions(tab, input, r, id, database.PostgreSQL)
			v.Frame()
			if v.HasText("display name") {
				t.Fatal("stale metadata reopened column suggestions")
			}
		})
	}
}

func TestSQLCompletionColumnsSurviveLargeCatalog(t *testing.T) {
	schemas, metadata := completionFixture()
	for i := 0; i < completionLimit*2; i++ {
		schemas[0].Tables = append(schemas[0].Tables, database.Table{Schema: "public", Name: fmt.Sprintf("extra_%04d", i)})
	}
	items, _ := completionsAt("SELECT | FROM public.users", database.PostgreSQL, schemas, metadata)
	if findCompletion(items, "id") == nil || findCompletion(items, "display name") == nil {
		t.Fatal("table suggestions crowded out columns")
	}
	if len(items) == 0 || items[0].Kind != editor.CompletionField {
		t.Fatal("columns are not prioritized")
	}
}

func TestBigQueryProjectCompletion(t *testing.T) {
	for _, prefix := range []string{"sample", "sample-pro", "`", "`sample-pro"} {
		sql := "SELECT * FROM " + prefix
		context := sqlCompletionContext(sql, len(sql), database.BigQuery)
		items, _ := sqlCompletions(context, database.BigQuery, nil, nil, "sample-project")
		if context.start != len("SELECT * FROM ") || len(items) != 1 || items[0].Insert != "`sample-project`" {
			t.Fatalf("completion for %q starts at %d with items %+v", prefix, context.start, items)
		}
		if strings.HasPrefix(prefix, "`") && !strings.HasPrefix(items[0].FilterText, prefix) {
			t.Fatalf("native completion filter would hide %q for prefix %q", items[0].Label, prefix)
		}
	}
}

func TestBigQueryCompletionOutsideDatasetPreview(t *testing.T) {
	schema := largeExplorerSchema("my-project", "raw", explorerObjectLimit)
	schema.Partial = true
	view := database.Table{Project: schema.Project, Schema: schema.Name, Name: "events_late", Kind: "Views"}
	settings := database.Config{Project: schema.Project, Dataset: schema.Name}
	for _, tc := range []struct{ input, insert string }{
		{"raw.events_l", "`events_late`"},
		{"`my-project`.raw.events_l", "`events_late`"},
		{"`my-project.raw.events_l", "`my-project.raw.events_late`"},
		{"`raw.events_l", "`raw.events_late`"},
		{"events_l", "`my-project.raw.events_late`"},
	} {
		sql := "SELECT * FROM " + tc.input
		c := sqlCompletionContext(sql, len(sql), database.BigQuery)
		found := bigQueryCompletionSchema(c, []database.Schema{schema}, settings)
		if found == nil || found.ID() != schema.ID() {
			t.Fatalf("lookup scope for %q: %+v (%+v)", tc.input, found, c)
		}
		items := bigQueryCompletionItems(c, *found, []database.Table{view}, []database.Schema{schema}, nil, nil)
		if len(items) != 1 || items[0].Insert != tc.insert || items[0].Label != view.Name {
			t.Fatalf("completion for %q: %+v, want insert %q", tc.input, items, tc.insert)
		}
		if c.openBacktick && !strings.HasPrefix(items[0].FilterText, tc.input) {
			t.Fatalf("native filter would hide %+v for %q", items[0], tc.input)
		}
	}
	sql := "SELECT * FROM events_l"
	c := sqlCompletionContext(sql, len(sql), database.BigQuery)
	if found := bigQueryCompletionSchema(c, []database.Schema{schema}, database.Config{}); found == nil || found.ID() != schema.ID() {
		t.Fatal("unqualified completion should search the sole large dataset")
	}
	other := database.Schema{Project: schema.Project, Name: "other", Loaded: true, Partial: true}
	if bigQueryCompletionSchema(c, []database.Schema{schema, other}, database.Config{}) != nil {
		t.Fatal("unqualified completion must not fan out across large datasets")
	}
	sql = "SELECT raw.events_l"
	c = sqlCompletionContext(sql, len(sql), database.BigQuery)
	if bigQueryCompletionSchema(c, []database.Schema{schema}, settings) != nil {
		t.Fatal("expression completion must not search the remote table catalog")
	}
}

func TestBigQueryColumnCompletionOutsideDatasetPreview(t *testing.T) {
	table := database.Table{Project: "warehouse", Schema: "raw", Name: "late_events"}
	schema := largeExplorerSchema(table.Project, table.Schema, explorerObjectLimit)
	schema.Partial = true
	schemas := []database.Schema{schema}
	metadata := map[string]database.TableMetadata{table.ID(): {Kind: "Views", Columns: []database.Column{
		{Name: "event_id", Type: "INT64"},
		{Name: "payload", Type: "RECORD", Fields: []database.Column{{Name: "city", Type: "STRING"}}},
	}}}
	for _, tc := range []struct{ sql, field, typ string }{
		{"SELECT event_| FROM `warehouse.raw.late_events`", "event_id", "INT64"},
		{"SELECT e.event_| FROM `warehouse.raw.late_events` AS e", "event_id", "INT64"},
		{"SELECT e.payload.c| FROM raw.late_events e", "city", "STRING"},
		{"SELECT late_events.event_| FROM late_events", "event_id", "INT64"},
		{"SELECT * FROM `warehouse.raw.late_events` e WHERE e.event_|", "event_id", "INT64"},
		{"WITH src AS (SELECT * FROM raw.late_events) SELECT src.event_| FROM src", "event_id", "INT64"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			c := sqlCompletionContext(strings.Replace(tc.sql, "|", "", 1), strings.IndexByte(tc.sql, '|'), database.BigQuery)
			c.defaultDataset = database.Schema{Project: table.Project, Name: table.Schema}
			items, missing := sqlCompletions(c, database.BigQuery, schemas, nil)
			if len(missing) != 1 || missing[0].ID() != table.ID() || findCompletion(items, tc.field) != nil {
				t.Fatalf("expected one exact metadata lookup, got %+v and %+v", missing, items)
			}
			items, missing = sqlCompletions(c, database.BigQuery, schemas, metadata)
			if item := findCompletion(items, tc.field); item == nil || item.Detail != tc.typ || len(missing) != 0 {
				t.Fatalf("expected typed field from verified metadata, got %+v with missing %+v", items, missing)
			}
		})
	}
	ambiguous := append([]database.Schema{schema}, database.Schema{Project: "other", Name: "raw", Loaded: true, Partial: true})
	items, missing := completionsAt("SELECT e.event_| FROM raw.late_events e", database.BigQuery, ambiguous, metadata)
	if len(missing) != 0 || findCompletion(items, "event_id") != nil {
		t.Fatalf("ambiguous dataset resolved to a table: %+v, %+v", missing, items)
	}
	items, missing = completionsAt("WITH late_events AS (SELECT 1 AS local_id) SELECT e.| FROM late_events e", database.BigQuery, schemas, metadata)
	if len(missing) != 0 || findCompletion(items, "local_id") == nil || findCompletion(items, "event_id") != nil {
		t.Fatalf("CTE alias was shadowed by a physical relation: %+v, %+v", missing, items)
	}
}
