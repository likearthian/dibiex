package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"dibiex/internal/database"
)

func (a *App) estimateBigQuery(query string) {
	tab, client, win := a.currentEditor(), a.client, a.win
	if tab == nil || client.Engine() != database.BigQuery || win == nil || a.queryBusy() {
		return
	}
	a.storeQueryView(tab)
	ctx, cancel := context.WithTimeout(a.connectionContext(), 30*time.Second)
	e := &tab.execution
	started, line := time.Now(), max(1, a.executionLine)
	e.running, e.cancel, e.started, e.sql, e.line = true, cancel, started, query, line
	e.status, e.errorText, e.output = "Estimating BigQuery scan…", "", true
	a.hideResults = false
	a.loadQueryView(tab)
	go func() {
		defer cancel()
		bytes, err := client.EstimateBigQuery(ctx, query)
		elapsed := time.Since(started)
		win.Update(func() {
			if a.closed || a.client != client || e.started != started || !slices.Contains(a.tabs, tab) {
				return
			}
			e.running, e.cancel, e.elapsed = false, nil, elapsed
			e.status = "BigQuery dry run succeeded · scan estimate unavailable"
			if err != nil {
				e.status, e.errorText = "BigQuery validation failed", err.Error()
				if row, col := queryErrorPosition(err, query); row > 0 {
					e.errorText += fmt.Sprintf("\nEditor line %d, column %d", line+row-1, col)
				}
			} else if bytes != nil {
				capText := "BigQuery project default"
				if cap := client.Settings().MaxBytesBilled; cap > 0 {
					capText = fmt.Sprintf("%d bytes", cap)
				}
				e.status = fmt.Sprintf("BigQuery dry run · estimated bytes processed: %d (%.2f MiB) · billing cap: %s", *bytes, float64(*bytes)/(1<<20), capText)
			}
			if a.currentEditor() == tab {
				a.loadQueryView(tab)
			}
		})
	}()
}
