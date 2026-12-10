package app

import (
	"strings"
	"testing"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func TestAdobeIdentityMapTree(t *testing.T) {
	raw := `[ECID -> "{(ambiguous,12345678901234567890123456789012345678,f)}",msisdn -> "{(authenticated,00123,t),(loggedOut,\"name,alias\",f)}"]`
	nodes := adobeIdentityMapTree(raw)
	if len(nodes) != 1 || nodes[0].Value != "Map" || len(nodes[0].Children) != 2 {
		t.Fatal("namespace map did not decode")
	}
	ecid, mobile := nodes[0].Children[0], nodes[0].Children[1]
	if ecid.Name != "ECID" || mobile.Name != "msisdn" || len(mobile.Children) != 2 {
		t.Fatal("namespace arrays were lost")
	}
	if got := ecid.Children[0].Children[1].Value; got != `"12345678901234567890123456789012345678"` {
		t.Fatalf("ECID string changed: %q", got)
	}
	if got := mobile.Children[0].Children; got[0].Value != `"authenticated"` || got[1].Value != `"00123"` || got[2].Value != "true" {
		t.Fatal("authenticated identity fields changed")
	}
	if got := mobile.Children[1].Children[1].Value; got != `"name,alias"` {
		t.Fatal("quoted composite field did not survive decoding")
	}
	jsonText := formattedCellJSON(raw, nodes)
	if !strings.Contains(jsonText, "\n  \"ECID\": [") || !strings.Contains(jsonText, `"id": "00123"`) {
		t.Fatal("Adobe identity map did not format as indented JSON")
	}
	if got := resultFieldCopyText(mobile.Children[0].Children[1]); got != "00123" {
		t.Fatalf("copied ID = %q", got)
	}
	if got := formattedCellJSON("[]", adobeIdentityMapTree("[]")); got != "{}" {
		t.Fatalf("empty Adobe identity map formatted as %q", got)
	}
	for _, invalid := range []string{
		`[ECID -> "{(ambiguous,123,t)}"`,
		`[ECID -> "{(ambiguous,123,unknown)}"]`,
		`[ECID -> "{(ambiguous,123,t),}"]`,
	} {
		if adobeIdentityMapTree(invalid) != nil {
			t.Fatalf("partial parse accepted %q", invalid)
		}
	}
}

func TestNestedResultCellMenuAndRawFallback(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 55, hideSearch: true}
	a.addQuery("SELECT payload")
	raw := `[[[123456789012345678901]],[],null]`
	tab := a.currentEditor()
	result := database.Result{
		Columns: []string{"payload"}, ColumnTypes: []string{"RECORD"}, Rows: [][]string{{raw}},
		RecordFields: map[int][]database.ResultField{0: {
			{Name: "items", Type: "RECORD[]", Fields: []database.ResultField{{Name: "id", Type: "NUMERIC"}}},
			{Name: "empty", Type: "RECORD[]", Fields: []database.ResultField{{Name: "id", Type: "NUMERIC"}}},
			{Name: "missing", Type: "RECORD", Fields: []database.ResultField{{Name: "id", Type: "NUMERIC"}}},
		}},
	}
	a.finishTabQuery(tab, result, nil, "SELECT payload", false, 1, 0, nil)
	v := ui.NewTester(a.view, 1180, 780)
	cell, ok := v.Find(raw)
	if !ok {
		t.Fatal("result cell is missing")
	}
	v.RightClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
	if err := v.ChooseMenuItem("View nested value…"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Expand items", "Expand [0]"} {
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !v.HasText("123456789012345678901") {
		t.Fatal("nested JSON number lost precision")
	}
	var copied string
	a.resultCell.copyText = func(text string) { copied = text }
	if err := v.Click("Copy id value"); err != nil {
		t.Fatal(err)
	}
	if copied != "123456789012345678901" || !v.HasText("Copied id") {
		t.Fatal("clicking a field did not copy its full value and confirm the copy")
	}
	if err := v.Click("Show JSON"); err != nil {
		t.Fatal(err)
	}
	f := a.resultCell
	if f == nil || !f.showJSON || f.raw != raw || !f.code.ReadOnly ||
		!strings.Contains(f.code.Buffer.String(), "\n      \"id\": 123456789012345678901") {
		t.Fatal("JSON view did not preserve and format the loaded value")
	}
	if _, ok := v.Find("JSON value"); !ok {
		t.Fatal("the JSON editor is unavailable")
	}
	if err := v.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if a.resultCell != nil {
		t.Fatal("closing the viewer retained the cell")
	}
	a.openResultCell("payload", `{"truncated":…`, "", nil)
	v.Frame()
	if !a.resultCell.showJSON || a.resultCell.nodes != nil || a.resultCell.code.Buffer.String() != `{"truncated":…` ||
		!v.HasText("Tree view is unavailable for this value.") {
		t.Fatal("an incomplete cell must display its raw text")
	}
}

func TestWideJSONResultCell(t *testing.T) {
	raw := `{"items":[` + strings.Repeat(`{"active":true,"rank":1},`, 375) + `{}]}`
	a := &App{}
	a.openResultCell("payload", raw, "", nil)
	view := a.resultCell
	if len(view.nodes) != 1 || len(view.nodes[0].Children[0].Children) != 376 {
		t.Fatal("wide JSON did not load the complete tree")
	}
	if view.raw != raw || !strings.Contains(view.jsonText, `"active": true`) {
		t.Fatal("wide JSON did not preserve the raw value and produce formatted JSON")
	}
	oversized := `[` + strings.Repeat(`0,`, 4095) + `0]`
	a.openResultCell("payload", oversized, "", nil)
	if view := a.resultCell; len(view.nodes) != 0 || view.code.Buffer.String() != oversized {
		t.Fatal("JSON above the node limit must still fall back to raw text")
	}
}

func TestDoubleClickOpensTheResultCellViewer(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 55, hideSearch: true, hideExplorer: true}
	a.addQuery("SELECT payload")
	const raw = `{"selected": true}`
	result := database.Result{Columns: []string{"name", "payload"}, Rows: [][]string{
		{"other", `{"selected": false}`},
		{"target", raw},
	}}
	a.finishTabQuery(a.currentEditor(), result, nil, "SELECT payload", false, 1, 0, nil)
	v := ui.NewTester(a.view, 800, 650)
	value, ok := v.Find(raw)
	if !ok {
		t.Fatal("result cell is missing")
	}
	x, y := value.X+value.W/2, value.Y+value.H/2
	v.ClickAt(x, y)
	if a.resultCell != nil {
		t.Fatal("a single click opened the viewer")
	}
	v.ClickAt(x, y)
	if f := a.resultCell; f == nil || f.column != "payload" || f.raw != raw {
		t.Fatal("double-click did not open the exact cell value")
	}
}
