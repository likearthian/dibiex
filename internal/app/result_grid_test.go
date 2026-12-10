package app

import (
	"encoding/csv"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func TestResultFilteringSortingAndCopy(t *testing.T) {
	r := database.Result{Columns: []string{"name", "note"}, Rows: [][]string{{"Beta", "NULL"}, {"alpha", "a,b\n\"quote\""}, {"Beta", "[BLOB: 4 bytes]"}}}
	v := resultView{filter: "beta", scope: "0", sort: ui.SortOrder{Column: "1", Descending: true}}
	if got := resultRowOrder(r, &v); !reflect.DeepEqual(got, []int{2, 0}) {
		t.Fatalf("filtered sort: %v", got)
	}
	v.filter, v.scope = "null", "1"
	if got := resultRowOrder(r, &v); !reflect.DeepEqual(got, []int{0}) {
		t.Fatalf("column scope: %v", got)
	}
	v.scope = "0"
	if got := resultRowOrder(r, &v); len(got) != 0 {
		t.Fatalf("filter leaked to another column: %v", got)
	}
	text := resultDelimited(r, []int{1, 0, 2}, []int{1, 0}, ',')
	parsed, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	want := [][]string{{"note", "name"}, {"a,b\n\"quote\"", "alpha"}, {"NULL", "Beta"}, {"[BLOB: 4 bytes]", "Beta"}}
	if err != nil || !reflect.DeepEqual(parsed, want) {
		t.Fatalf("CSV lost data: %v %v", parsed, err)
	}
	if r.Rows[0][0] != "Beta" {
		t.Fatal("sorting mutated snapshot")
	}
}

func TestResultCellBlockUsesVisibleColumnOrder(t *testing.T) {
	v := resultView{}
	v.selection.Add(0)
	v.selection.Add(2)
	g := ui.ListState{Columns: ui.TableLayout{Order: []string{"2", "0", "1"}}, Cells: ui.ColumnRange{Anchor: "2", Cursor: "0"}}
	rows, cols := resultSelectedBlock(&g, &v, []int{4, 3, 2, 1}, []int{0, 2}, 0)
	if !reflect.DeepEqual(rows, []int{4, 2}) || !reflect.DeepEqual(cols, []int{2, 0}) {
		t.Fatalf("wrong block: %v %v", rows, cols)
	}
}

func TestThemeToggleUpdatesSelectedResultCells(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 55, hideSearch: true, themeMode: "dark"}
	a.addQuery("SELECT value")
	a.finishTabQuery(a.currentEditor(), database.Result{
		Columns: []string{"value"}, Rows: [][]string{{"selected result"}},
	}, nil, "SELECT value", false, 1, 0, nil)
	v := ui.NewTester(a.view, 1180, 780)
	if err := v.Click("Switch to light theme"); err != nil {
		t.Fatal(err)
	}
	if err := v.Click("selected result"); err != nil {
		t.Fatal(err)
	}
	if a.themeMode != "light" || !a.grid.CellSelected(0, 1) ||
		a.grid.CellsStyle.Cell != ui.Hex("#2457a5") || a.grid.CellsStyle.CellText != ui.Hex("#ffffff") {
		t.Fatal("Light theme did not paint the selected cell with its contrasting colors")
	}
	if err := v.Click("Switch to dark theme"); err != nil {
		t.Fatal(err)
	}
	if a.themeMode != "dark" || !a.grid.CellSelected(0, 1) || a.grid.CellsStyle != (ui.CellsStyle{}) {
		t.Fatal("Dark theme did not restore its selection palette and keep the selected cell")
	}
}

func TestSwitchFromConsoleResultsToTableView(t *testing.T) {
	client, schemas := workspaceClient(t, "sample")
	a := &App{explorerWidth: 260, editorPercent: 60, hideSearch: true}
	a.installConnection(client, nil, schemas, "Local", "")
	defer a.cancelConnections()
	a.addQuery("SELECT 'console row'")
	console := a.currentEditor()
	consoleResult := database.Result{Columns: []string{"value"}, Rows: [][]string{{"console row"}}}
	a.finishTabQuery(console, consoleResult, nil, "SELECT 'console row'", false, 1, 0, nil)
	a.addQuery("SELECT * FROM sample")
	table := a.currentEditor()
	table.name = "sample"
	table.tableView = &database.Table{Schema: "main", Name: "sample"}
	tableResult := database.Result{Columns: []string{"value"}, Rows: [][]string{{"table row"}}}
	a.finishTabQuery(table, tableResult, nil, "SELECT * FROM sample", false, 1, 0, nil)
	a.selectQueryTab(0)
	tester := ui.NewTester(a.view, 1180, 780)
	for _, step := range []struct{ label, row string }{
		{"sample", "table row"},
		{"console.sql", "console row"},
		{"sample", "table row"},
	} {
		if err := tester.Click(step.label); err != nil {
			t.Fatal(err)
		}
		if !tester.HasText(step.row) {
			t.Fatalf("%s did not show %q", step.label, step.row)
		}
	}
}

func TestResultDistinguishesSQLNullFromText(t *testing.T) {
	a := &App{}
	a.addQuery("SELECT NULL, 'NULL'")
	tab := a.currentEditor()
	result := database.Result{
		Columns: []string{"missing", "text"},
		Rows:    [][]string{{"NULL", "NULL"}},
		Nulls:   [][]bool{{true, false}},
	}
	a.finishTabQuery(tab, result, nil, "SELECT NULL, 'NULL'", false, 1, 0, nil)
	tester := ui.NewTester(func(c *ui.Context) {
		a.resultGrid(c, paletteOf(c))
	}, 800, 400)
	if !tester.HasText("⟨NULL⟩") || !tester.HasText("NULL") {
		t.Fatal("grid did not distinguish SQL NULL from the string NULL")
	}
}

func TestResultShowsLoadingWhileQueryRuns(t *testing.T) {
	a := &App{}
	a.addQuery("SELECT 1")
	tab := a.currentEditor()
	if !a.prepareResultTab(tab) {
		t.Fatal("could not prepare result tab")
	}
	tab.execution.running = true
	a.loadQueryView(tab)
	tester := ui.NewTester(func(c *ui.Context) {
		a.resultGrid(c, paletteOf(c))
	}, 800, 400)
	if !tester.HasText("Running query…") || tester.HasText("No result set") {
		t.Fatal("pending result did not show its loading state")
	}
	tab.execution.running = false
	tab.execution.pendingResult = nil
	tester.Frame()
	if tester.HasText("Running query…") || !tester.HasText("No result set") {
		t.Fatal("idle result did not restore its empty state")
	}
	previous := database.Result{Columns: []string{"value"}, Rows: [][]string{{"previous row"}}}
	a.finishTabQuery(tab, previous, nil, "SELECT 1", false, 1, 0, nil)
	tester.Frame()
	if !tester.HasText("previous row") {
		t.Fatal("completed query did not show its result")
	}
	if !a.prepareResultTab(tab) {
		t.Fatal("could not reuse result tab")
	}
	tab.execution.running = true
	a.loadQueryView(tab)
	tester.Frame()
	if !tester.HasText("Running query…") || tester.HasText("previous row") {
		t.Fatal("reused result did not hide its previous rows while the query was running")
	}
	next := database.Result{Columns: []string{"value"}, Rows: [][]string{{"new row"}}}
	a.finishTabQuery(tab, next, nil, "SELECT 2", false, 1, 0, nil)
	tester.Frame()
	if !tester.HasText("new row") || tester.HasText("Running query…") {
		t.Fatal("completed query did not replace the loading state with new rows")
	}
}

func TestResultPanelControlsAndRetainedState(t *testing.T) {
	ui.RegisterFont(monoFont, "JetBrains Mono")
	a := &App{explorerWidth: 260, editorPercent: 55, connection: "Neon", hideSearch: true}
	a.addQuery("SELECT * FROM cameras")
	tab := a.currentEditor()
	r := database.Result{Columns: []string{"id", "site_id", "zone", "health"}, ColumnTypes: []string{"TEXT", "TEXT", "TEXT", "TEXT"}, Rows: [][]string{{"cam-04", "site-1", "Dockside", "online"}, {"cam-07", "site-1", "Gate", "online"}, {"cam-home", "site-2", "Main Hall", "offline"}}, Elapsed: 11 * time.Millisecond}
	a.finishTabQuery(tab, r, nil, "SELECT * FROM cameras", false, 1, r.Elapsed, nil)
	tester := ui.NewTester(a.view, 1180, 780)
	tester.SetDark(true)
	for _, label := range []string{"Filter loaded rows", "Show result SQL"} {
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	first := tab.execution.activeResult
	first.view.filter = "offline"
	tester.Frame()
	if !tester.HasText("cam-home") || tester.HasText("cam-04") {
		t.Fatal("filter did not restrict grid rows")
	}
	first.pinned = true
	a.prepareResultTab(tab)
	a.loadQueryView(tab)
	a.finishTabQuery(tab, r, nil, "SELECT 2", false, 1, r.Elapsed, nil)
	if tab.execution.activeResult.view.filter != "" {
		t.Fatal("new result inherited another result's filter")
	}
	a.selectResultTab(tab, first)
	if first.view.filter != "offline" || !first.view.showSQL {
		t.Fatal("result lost its presentation state")
	}
	first.view.filter, first.view.showSQL, first.view.showFilter = "", false, false
	tester.Frame()
	first.view.selection.Add(1)
	if err := tester.Click("health"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if first.view.sort.Column != "3" || first.view.selection.Len() != 0 {
		t.Fatal("header sort did not clear stale cell selection")
	}
	if got := resultRowOrder(r, &first.view); !reflect.DeepEqual(got, []int{2, 0, 1}) {
		t.Fatalf("header sort order: %v", got)
	}
	for _, width := range []int{1180, 800} {
		tester.SetSize(width, 780)
		for _, label := range []string{"Export Data", "Result columns", "Next results page", "Hide results · Alt+8"} {
			box, ok := tester.Find(label)
			if !ok || box.X < 0 || box.X+box.W > float32(width)+1 {
				t.Fatalf("control outside %d: %s %+v", width, label, box)
			}
		}
	}
	if dir := os.Getenv("DBCRAFT_SCREENSHOTS"); dir != "" {
		tester.SetSize(1180, 780)
		f, err := os.Create(filepath.Join(dir, "result-panel-dark.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tester.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}
