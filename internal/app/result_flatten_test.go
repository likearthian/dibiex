package app

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func TestFlattenResult(t *testing.T) {
	original := database.Result{
		Columns: []string{"id", "customer", "record", "mixed"},
		Rows: [][]string{
			{"1", `{"address":{"city":"Jakarta"},"a.b":true,"tags":["home"],"id":123456789012345678901}`, `[["Alice"],[1,2]]`, `{"x":1}`},
			{"2", `{"address":null,"order":12,"id":null}`, "NULL", "plain text"},
		},
		Nulls: [][]bool{nil, {false, false, true}},
		RecordFields: map[int][]database.ResultField{2: {
			{Name: "details", Type: "RECORD", Fields: []database.ResultField{{Name: "name", Type: "STRING"}}},
			{Name: "scores", Type: "INTEGER[]"},
		}},
	}
	got := flattenResult(context.Background(), original)
	wantColumns := []string{"id", "customer.address.city", `customer.a\.b`, "customer.tags", "customer.id", "customer.order", "record.details.name", "record.scores", "mixed"}
	wantRows := [][]string{
		{"1", "Jakarta", "true", `["home"]`, "123456789012345678901", "NULL", "Alice", "[1,2]", `{"x":1}`},
		{"2", "NULL", "NULL", "NULL", "NULL", "12", "NULL", "NULL", "plain text"},
	}
	if !slices.Equal(got.Columns, wantColumns) || !reflect.DeepEqual(got.Rows, wantRows) {
		t.Fatalf("projection = %v, %v", got.Columns, got.Rows)
	}
	if got.ColumnTypes[6] != "STRING" || got.ColumnTypes[7] != "INTEGER[]" {
		t.Fatal("record leaf types were lost")
	}
	if !got.IsNull(0, 5) || !got.IsNull(1, 6) || got.IsNull(0, 6) {
		t.Fatal("projection lost null distinctions")
	}
	if original.Columns[1] != "customer" || original.Rows[0][1][0] != '{' {
		t.Fatal("flattening mutated the original result")
	}
}

func TestFlattenedResultToggle(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 55, hideExplorer: true}
	a.addQuery("SELECT customer")
	tab := a.currentEditor()
	raw := `{"id":42,"address":{"city":"Jakarta"}}`
	a.finishTabQuery(tab, database.Result{Columns: []string{"customer"}, Rows: [][]string{{raw}}}, nil, "SELECT customer", false, 1, 0, nil)
	tester := ui.NewTester(a.view, 1180, 780)
	toggle := func(label string) {
		t.Helper()
		if err := tester.Click("Result columns"); err != nil {
			t.Fatal(err)
		}
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	toggle("Flatten nested columns")
	if !tester.HasText("customer.address.city") || !tester.HasText("Jakarta") {
		t.Fatal("the grid did not render the flattened fields")
	}
	if a.result.Rows[0][0] != raw || tab.execution.activeResult.result.Rows[0][0] != raw {
		t.Fatal("the grid replaced the original result")
	}
	toggle("Show nested columns")
	if tester.HasText("customer.address.city") || !tester.HasText(raw) {
		t.Fatal("the toggle did not restore the original grid")
	}
}
