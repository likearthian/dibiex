package app

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestQueryRecoveryRestoresDraftsInWorkspaceOrder(t *testing.T) {
	a := &App{queryWorkspace: "Development"}
	a.addQuery("SELECT 1;\r\nSELECT 2;")
	dev := a.queryOwner("Development")
	dev.addQuery("already closed")
	dev.closeTab(dev.currentEditor())
	dev.addQuery("")
	analytics := a.queryOwner("Analytics")
	record := savedQuery{ID: "summary", Name: "Summary.sql", SQL: "SELECT 3;", Connection: "Analytics"}
	analytics.openSavedQuery(record)
	analytics.setQuery("SELECT 4;")
	analytics.addQuery("discard me")
	analytics.closeTab(analytics.currentEditor())
	dev.selectQueryTab(0)

	path := filepath.Join(t.TempDir(), "query-session.json")
	want := a.captureQueryTabs()
	if err := writeQueryRecovery(path, want); err != nil {
		t.Fatal(err)
	}
	tabs, err := readQueryRecovery(path)
	if err != nil {
		t.Fatal(err)
	}
	restarted := &App{}
	w := restarted.ensureWorkspace()
	w.queries, w.queriesLoaded = []savedQuery{record}, true
	restarted.ensureQueryOwners()
	restarted.restoreQueryTabs(tabs)
	if got := restarted.captureQueryTabs(); !slices.Equal(got, want) {
		t.Fatalf("restored session = %+v, want %+v", got, want)
	}
	if w.active.client != nil || w.active.workspaceName() != "Development" ||
		w.active.currentEditor().sqlDraft() != "SELECT 1;\r\nSELECT 2;" {
		t.Fatal("restart changed the selected draft or opened a database connection")
	}
	if tab := restarted.queryOwner("Analytics").currentEditor(); !tab.unsaved() || w.queries[0].SQL != "SELECT 3;" {
		t.Fatal("recovery replaced the saved query or lost its unsaved changes")
	}
	w.active.addQuery("")
	if w.active.currentEditor().name != "query-4.sql" {
		t.Fatal("new tab reused a restored console name")
	}
	if err := writeQueryRecovery(path, nil); err != nil {
		t.Fatal(err)
	}
	if tabs, err := readQueryRecovery(path); err != nil || len(tabs) != 0 {
		t.Fatalf("closing all tabs left recovery entries: %v, %v", tabs, err)
	}
}

func TestUnsavedQueryClosePrompt(t *testing.T) {
	a := &App{explorerWidth: 260, editorPercent: 60, hideResults: true}
	a.addQuery("SELECT 1;")
	tab := a.currentEditor()
	v := ui.NewTester(a.view, 1180, 780)
	closeTab := func() {
		t.Helper()
		r, ok := v.Find("console.sql")
		if !ok {
			t.Fatal("query tab disappeared")
		}
		v.Move(r.X+r.W/2, r.Y+r.H/2)
		if err := v.Click("Close tab console.sql"); err != nil {
			t.Fatal(err)
		}
		v.Frame()
		if !v.HasText("Save changes before closing?") {
			t.Fatal("unsaved changes did not prompt")
		}
	}
	closeTab()
	if err := v.Click("Cancel"); err != nil || a.currentEditor() != tab {
		t.Fatalf("cancel did not keep the draft open: %v", err)
	}
	closeTab()
	if err := v.Click("Save"); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if !a.showQueryName || a.queryName.tab != tab || a.queryName.done == nil {
		t.Fatal("saving an unnamed draft did not open the naming dialog")
	}
	if err := v.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	closeTab()
	if err := v.Click("Discard"); err != nil || a.currentEditor() != nil {
		t.Fatalf("discard did not remove the draft: %v", err)
	}
}

func TestOpenedSQLFileOnlyChangesOnExplicitSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.sql")
	original := "SELECT 1;\r\nSELECT 2;\r\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	tab := newQueryTab(1, "script.sql", original)
	tab.filePath, tab.savedSQLHash = path, sha256.Sum256([]byte(original))
	if tab.unsaved() {
		t.Fatal("an untouched CRLF file is marked as modified")
	}
	tab.state.Buffer.Set("SELECT 3;\r\n")
	if !tab.unsaved() {
		t.Fatal("an edited file is marked as saved")
	}
	a := &App{tabs: []*queryTab{tab}}
	restarted := &App{}
	restarted.restoreQueryTabs(a.captureQueryTabs())
	recovered := restarted.ensureWorkspace().active.currentEditor()
	if recovered.filePath != path || recovered.sqlDraft() != tab.sqlDraft() || !recovered.unsaved() {
		t.Fatal("restart lost the file binding or its draft")
	}
	assertContents := func(want string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatalf("file = %q, %v, want %q", data, err, want)
		}
	}
	assertContents(original)
	sql := tab.sqlDraft()
	if err := writeOpenedSQLFile(path, sql, tab.savedSQLHash); err != nil {
		t.Fatal(err)
	}
	assertContents(sql)
	if err := writeOpenedSQLFile(path, "SELECT 4;", tab.savedSQLHash); err == nil {
		t.Fatal("a stale draft overwrote an external edit")
	}
	assertContents(sql)
}
