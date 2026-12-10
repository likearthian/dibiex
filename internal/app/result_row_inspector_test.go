package app

import (
	"strings"
	"testing"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func TestResultRowInspectorPreservesLongJSON(t *testing.T) {
	value := strings.Repeat("x", 96<<10)
	raw := `{"description":"` + value + `"}`
	a := &App{result: database.Result{Columns: []string{"payload"}, Rows: [][]string{{raw}}}}
	a.syncResultRow(&queryResultTab{}, 0)
	field := a.inspectorResult.fields[0]
	if len(field.Children) != 1 || field.Children[0].Value != `"`+value+`"` {
		t.Fatal("Inspector did not decode the entire long JSON value")
	}
	a.openResultCell("payload", raw, "", nil)
	if a.resultCell.raw != raw {
		t.Fatal("raw viewer did not retain the entire loaded value")
	}
}

func TestResultRowInspectorFollowsGridSelection(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 55, hideExplorer: true, hideSearch: true}
	a.addQuery("SELECT id, payload, note")
	tab := a.currentEditor()
	result := database.Result{Columns: []string{"id", "payload", "note"}, Rows: [][]string{
		{"first", `{"customer":{"tier":"gold"}}`, "original note"},
		{"second", `{"customer":{"tier":"silver"}}`, "NULL"},
	}}
	a.finishTabQuery(tab, result, nil, "SELECT id, payload, note", false, 1, 0, nil)
	tab.execution.activeResult.view.hidden = map[int]bool{2: true}
	v := ui.NewTester(a.view, 800, 650)
	if err := v.Click("first"); err != nil {
		t.Fatal(err)
	}
	if !a.showInspector || a.inspectorResult == nil || a.inspectorResult.index != 0 || len(a.inspectorResult.fields) != 3 {
		t.Fatal("selecting a cell did not inspect its complete row")
	}
	if err := v.Click("Expand customer"); err != nil {
		t.Fatal(err)
	}
	if !v.HasText("tier") || !v.HasText(`"gold"`) || !v.HasText("original note") {
		t.Fatal("Inspector did not show the nested value and hidden column")
	}
	if err := v.Click("second"); err != nil {
		t.Fatal(err)
	}
	if a.inspectorResult == nil || a.inspectorResult.index != 1 || !v.HasText("NULL") || v.HasText("original note") {
		t.Fatal("narrow result Inspector did not follow the selected row")
	}
	v.Key(0, ui.KeyUp)
	if a.inspectorResult == nil || a.inspectorResult.index != 0 {
		t.Fatal("Inspector did not follow keyboard selection")
	}
	a.finishTabQuery(tab, result, nil, "SELECT id, payload, note", false, 1, 0, nil)
	v.Frame()
	if a.inspectorResult != nil || !v.HasText("Select a result row or cell.") {
		t.Fatal("rerunning the query retained a stale row inspector")
	}
}
