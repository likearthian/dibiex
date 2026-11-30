package app

import "github.com/egoist/mygo/ui"

type queryReconnect struct {
	tab        *queryTab
	connection string
	sql        string
	line       int
	write      bool
}

func (a *App) queryReconnectConnection() (savedConnection, bool) {
	name := a.workspaceName()
	if a.queryWorkspace == "" && a.lastConnection == nil {
		return savedConnection{}, false
	}
	for _, saved := range a.connections {
		if saved.Name == name {
			return saved, true
		}
	}
	if a.lastConnection != nil && a.lastConnection.Name == name {
		return *a.lastConnection, true
	}
	return savedConnection{}, false
}

func (a *App) canRunQuery() bool {
	if a.queryBusy() || a.currentEditor() == nil {
		return false
	}
	if a.client != nil {
		return true
	}
	_, ok := a.queryReconnectConnection()
	return ok && !a.connectionStoreBusy && !a.showConnection && !a.showQueryReconnect
}

func (a *App) promptQueryReconnect(tab *queryTab, sql string, write bool) {
	saved, ok := a.queryReconnectConnection()
	if !ok || !a.canRunQuery() {
		return
	}
	a.reconnectQuery = &queryReconnect{tab: tab, connection: saved.Name, sql: sql, line: a.executionLine, write: write}
	a.showQueryReconnect = true
}

func (a *App) queryReconnectDialog(c *ui.Context, k palette) {
	if !a.showQueryReconnect {
		return
	}
	request := a.reconnectQuery
	confirmed := false
	ui.Modal(c.Key("query-reconnect"), &a.showQueryReconnect, func() {
		ui.Column(c).Width(360).Gap(12).Children(func() {
			ui.Text(c, "Reconnect to run query?").FontSize(17).FontWeight(600).TextColor(k.text)
			ui.Text(c, request.connection+" is disconnected. Reconnect and run the query?").TextColor(k.muted)
			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "Cancel").Clicked() {
					a.showQueryReconnect = false
				}
				if ui.PrimaryButton(c, "Reconnect and run").Disabled(a.connectionStoreBusy).Clicked() {
					a.showQueryReconnect = false
					confirmed = true
				}
			})
		})
	})
	if !a.showQueryReconnect {
		a.reconnectQuery = nil
	}
	if confirmed && a.currentEditor() == request.tab {
		if saved, ok := a.queryReconnectConnection(); ok && saved.Name == request.connection {
			a.requestConnectionForQuery(saved, false, request)
		}
	}
}

func (a *App) resumeReconnectedQuery(request *queryReconnect) {
	if request != nil && a.currentEditor() == request.tab && a.workspaceName() == request.connection {
		a.executionLine = request.line
		a.runAction(request.sql, request.write, "run")
	}
}
