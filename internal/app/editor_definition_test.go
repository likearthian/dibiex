package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestSQLDefinitionAt(t *testing.T) {
	table := database.Table{Project: "my-project", Schema: "analytics", Name: "events"}
	schemas := []database.Schema{{Project: table.Project, Name: table.Schema, Tables: []database.Table{table}}}
	for _, tc := range []struct {
		sql        string
		definition string
		wantTable  bool
	}{
		{"SELECT * FROM `my-project.analytics.eve|nts`", "", true},
		{"SELECT * FROM `my-project`.analytics.eve|nts e", "", true},
		{"SELECT * FROM absent.eve|nts", "", false},
		{"SELECT EVE|NTS() FROM `my-project.analytics.events`", "", false},
		{"SELECT * FROM eve|nts()", "", false},
		{"WITH events AS (SELECT 1) SELECT * FROM eve|nts", "events AS", false},
		{"SELECT cus|tomer.id FROM `my-project.analytics.events` AS customer", "customer", false},
		{"SELECT derived.id UNION ALL SELECT der|ived.id FROM (SELECT 1 AS id) derived", "derived", false},
		{"SELECT (SELECT inn|er_alias.id FROM (SELECT 1 AS id) inner_alias) FROM `my-project.analytics.events` outer_alias", "inner_alias", false},
		{"SELECT x.id UNION ALL SELECT x|.id", "", false},
		{"SELECT x|.id FROM (SELECT 1 AS id) x JOIN (SELECT 2 AS id) x ON TRUE", "", false},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			offset := strings.IndexByte(tc.sql, '|')
			sql := strings.Replace(tc.sql, "|", "", 1)
			target, ok := sqlDefinitionAt(sql, offset, database.BigQuery, false, schemas)
			if ok != (tc.wantTable || tc.definition != "") {
				t.Fatalf("unexpected definition: %+v, %v", target, ok)
			}
			if tc.wantTable && target.table.ID() != table.ID() {
				t.Fatalf("selected table %+v, want %+v", target.table, table)
			}
			if tc.definition != "" {
				want := strings.LastIndex(sql, tc.definition)
				if target.offset != want {
					t.Fatalf("jump to %d, want %d", target.offset, want)
				}
			}
		})
	}
}

func TestSQLDefinitionNativeNavigation(t *testing.T) {
	ctx := context.Background()
	client, err := database.Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	schemas, err := client.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{client: client, explorerWidth: 250, editorPercent: 55, hideExplorer: true, filter: "unrelated"}
	a.applyCatalog(schemas, true)
	sql := "SELECT customer.id FROM projects AS customer"
	a.addQuery(sql)
	tab := a.currentEditor()
	v := ui.NewTester(a.view, 1180, 780)
	r, ok := v.Find("SQL query editor")
	if !ok {
		t.Fatal("missing SQL editor")
	}
	x, y := r.X+115, r.Y+10
	v.Move(x, y)
	v.Advance(time.Second)
	if !v.HasText(definitionHint(sqlDefinitionTarget{offset: 0})) {
		t.Fatalf("missing derived object navigation cue: %v", v.Texts())
	}
	if len(tab.state.TextBackgrounds) != 0 {
		t.Fatal("navigation highlight appeared without the modifier")
	}
	v.HoldModifiers(ui.Cmd)
	start := strings.Index(sql, "customer")
	backgrounds := tab.state.TextBackgrounds
	if len(backgrounds) != 1 || backgrounds[0].Start != start || backgrounds[0].End != start+len("customer") {
		t.Fatalf("expected a highlight on the alias text, got %+v", backgrounds)
	}
	v.HoldModifiers(0)
	if len(tab.state.TextBackgrounds) != 0 {
		t.Fatal("navigation highlight remained after releasing the modifier")
	}
	v.HoldModifiers(ui.Cmd)
	v.Move(r.X+64, y)
	v.Advance(time.Second)
	if len(tab.state.TextBackgrounds) != 0 {
		t.Fatal("navigation highlight remained over a SQL keyword")
	}
	v.HoldModifiers(0)
	v.ClickAtWith(ui.Cmd, x, y)
	if got := tab.state.Cursor(); got != strings.LastIndex(sql, "customer") {
		t.Fatalf("Ctrl-click moved the caret to %d", got)
	}
	offset := strings.Index(sql, "projects") + 1
	tab.state.Select(offset, offset)
	v.Key(0, ui.KeyF12)
	if a.hideExplorer || a.selectedTree != "table:"+a.inspectorTable.ID() || a.inspectorTable.Name != "projects" {
		t.Fatalf("database object selection = %q, %+v", a.selectedTree, a.inspectorTable)
	}
	if _, found := v.Find("Inspect table projects"); !found {
		t.Fatal("selected table is not visible in the explorer")
	}
}

func TestSQLDefinitionUnloadedDataset(t *testing.T) {
	schema := database.Schema{Project: "my-project", Name: "analytics"}
	schemas := []database.Schema{schema, {Project: "other-project", Name: "analytics"}}
	sql := "SELECT * FROM `my-project.analytics.events`"
	target, ok := sqlDefinitionAt(sql, strings.Index(sql, "events"), database.BigQuery, false, schemas)
	if !ok || target.schema.ID() != schema.ID() || target.table.Name != "" {
		t.Fatalf("expected targeted catalog lookup, got %+v, %v", target, ok)
	}
	sql = "SELECT * FROM analytics.events"
	if _, ok := sqlDefinitionAt(sql, strings.Index(sql, "events"), database.BigQuery, false, schemas); ok {
		t.Fatal("ambiguous dataset offered navigation")
	}
}

func TestSQLAliasDefinitionAndHover(t *testing.T) {
	for _, tc := range []struct {
		sql, wantDeclaration, wantBody string
	}{
		{"SELECT 'express' AS shipping, 1 FROM orders ORDER BY ship|ping", "shipping,", "'express'"},
		{"SELECT price * quantity AS total FROM sales GROUP BY to|tal", "total FROM", "price * quantity"},
		{"SELECT ARRAY[1, 2] AS items ORDER BY it|ems", "items ORDER", "ARRAY[1, 2]"},
		{"SELECT (SELECT 1) result ORDER BY re|sult", "result ORDER", "(SELECT 1)"},
		{"SELECT d.to|tal FROM (SELECT SUM(price) AS total FROM sales) d", "total FROM", "SUM(price)"},
		{"WITH sales AS (SELECT 4 AS total) SELECT sales.to|tal FROM sales", "total)", "4"},
		{"SELECT to|tal FROM (SELECT 4 AS total) d", "total)", "4"},
		{"SELECT su|b.id FROM (SELECT 1 AS id) AS sub", "sub", "(SELECT 1 AS id)"},
		{"SELECT it|em FROM UNNEST([1, 2]) AS item", "item", "UNNEST([1, 2])"},
		{"SELECT o.id FROM orders AS o|", "orders AS", "orders"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			offset := strings.IndexByte(tc.sql, '|')
			sql := strings.Replace(tc.sql, "|", "", 1)
			target, ok := sqlDefinitionAt(sql, offset, database.BigQuery, false, nil)
			if !ok || target.offset != strings.LastIndex(sql, tc.wantDeclaration) {
				t.Fatalf("unexpected alias definition %+v, %v", target, ok)
			}
			hover := sqlHoverAt(sql, min(offset, len(sql)-1), database.BigQuery, false, nil, nil)
			if hover == nil || hover.body != tc.wantBody {
				t.Fatalf("alias hover = %+v, want expression %q", hover, tc.wantBody)
			}
		})
	}
	for _, query := range []string{"SELECT 1 AS a, 2 AS a ORDER BY a|", "SELECT 1 AS a WHERE a| > 0"} {
		offset := strings.IndexByte(query, '|')
		if target, ok := sqlDefinitionAt(strings.Replace(query, "|", "", 1), offset, database.BigQuery, false, nil); ok {
			t.Fatalf("unexpected alias definition in %q: %+v", query, target)
		}
	}
}

func TestBigQueryDefinitionOutsideDatasetPreview(t *testing.T) {
	schema := largeExplorerSchema("warehouse", "raw", explorerObjectLimit)
	schema.Partial = true
	a := &App{
		connection: "Warehouse", explorerWidth: 360, hideExplorer: true,
		explorerCatalog: database.ExplorerCatalog{Engine: database.BigQuery},
	}
	a.applyCatalog([]database.Schema{schema}, true)
	for _, path := range []string{"raw.events", "`warehouse.raw.events`", "events"} {
		sql := "SELECT * FROM " + path
		target, ok := sqlDefinitionAt(sql, strings.Index(sql, "events"), database.BigQuery, false, a.schemas, schema)
		if !ok || target.lookup.Project != "warehouse" || target.lookup.Label() != "raw.events" || target.table.Name != "" {
			t.Fatalf("definition for %q: %+v, %v", path, target, ok)
		}
	}

	sql := "SELECT * FROM `warehouse.raw.events`"
	a.addQuery(sql)
	tab := a.currentEditor()
	tab.engine = database.BigQuery
	table := database.Table{Project: "warehouse", Schema: "raw", Name: "events"}
	a.metadata = map[string]database.TableMetadata{table.ID(): {Kind: "Views", Columns: []database.Column{{Name: "event_id"}}}}
	tab.state.OnHover = func(r editor.HoverRequest) { a.hoverSQL(tab, r) }
	tab.state.OnDefinition = func(offset int) { a.goToSQLDefinition(tab, offset) }
	v := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().FillHeight().Children(func() {
			if !a.hideExplorer {
				a.sidebar(c, paletteOf(c))
			}
			editor.View(c.Key("test-editor"), &tab.state).Grow(1).FillHeight()
		})
	}, 1180, 780)
	r, ok := v.Find("SQL query editor")
	if !ok {
		t.Fatal("missing SQL editor")
	}
	y := r.Y + 10
	var x float32
	for pos := r.X + 70; pos < r.X+300; pos += 15 {
		v.Move(pos, y)
		v.Advance(time.Second)
		if v.HasText("raw.events") && v.HasText("1 columns") {
			x = pos
			break
		}
	}
	if x == 0 {
		t.Fatalf("missing table tooltip for an object outside the preview: %v", v.Texts())
	}
	v.ClickAtWith(ui.Cmd, x, y)
	if a.hideExplorer || a.selectedTree != "table:"+table.ID() || a.inspectorTable.Kind != "Views" {
		t.Fatalf("Ctrl+Click did not select the view: %q %+v", a.selectedTree, a.inspectorTable)
	}
	if _, ok := v.Find("Inspect table raw.events"); !ok {
		t.Fatal("selected view outside the preview is missing from the explorer")
	}
	if !v.HasText("Search for more\u2026") || v.HasText("Previous") || v.HasText("Next") {
		t.Fatal("expected dataset search instead of a pager")
	}
}
