package app

import "testing"

func TestUpdateRestartChecksBackgroundWorkspace(t *testing.T) {
	app := &App{}
	background := &App{tabs: []*queryTab{{}}}
	app.ensureWorkspace().sessions = []*App{app, background}
	tab := background.tabs[0]
	tab.execution.running = true
	if !app.updateWorkInProgress() {
		t.Fatal("restart would interrupt the query on an unselected connection")
	}
	tab.execution.running = false
	if app.updateWorkInProgress() {
		t.Fatal("restart remains blocked after the query finishes")
	}
}
