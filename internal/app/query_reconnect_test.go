package app

import (
	"testing"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func TestRestoredQueryReconnectConfirmation(t *testing.T) {
	a := &App{connections: []savedConnection{
		{Name: "Development", Config: database.Config{Engine: database.SQLite}},
		{Name: "Analytics", Config: database.Config{Engine: database.PostgreSQL}},
	}}
	a.restoreQueryTabs([]recoveredQueryTab{
		{Connection: "Development", Name: "Local query", SQL: "SELECT 1", ID: 1, Selected: true},
		{Connection: "Analytics", Name: "Report", SQL: "SELECT $$a;b$$;", ID: 1, Selected: true, Active: true},
	})
	owner := a.ensureWorkspace().active
	tab := owner.currentEditor()
	view := ui.NewTester(a.view, 1200, 680)
	if err := view.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if request := owner.reconnectQuery; !owner.showQueryReconnect || request == nil ||
		request.tab != tab || request.connection != "Analytics" || request.sql != "SELECT $$a;b$$;" ||
		owner.showConnection || owner.connecting {
		t.Fatalf("unexpected request before confirmation: %+v", request)
	}
	if err := view.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if owner.reconnectQuery != nil || owner.showConnection || owner.connecting {
		t.Fatal("cancel left a reconnect pending")
	}
	view.Key(ui.Cmd, ui.KeyEnter)
	view.Frame()
	if err := view.Click("Reconnect and run"); err != nil {
		t.Fatal(err)
	}
	if !owner.showConnection || !owner.connectionForm.credentialsOnly ||
		owner.connectionForm.name != "Analytics" || owner.reconnectQuery == nil || owner.connecting {
		t.Fatal("confirmation did not hand the pending query to its own sign-in dialog")
	}
	if err := view.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if owner.reconnectQuery != nil || owner.showConnection || owner.connecting {
		t.Fatal("canceling sign-in left a query pending")
	}
}
