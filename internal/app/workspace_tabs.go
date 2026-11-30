package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *connectionWorkspace) scrollQueryTabs(c *ui.Context, delta float32, precise bool) {
	scroll := &w.tabScroll
	animation := ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}
	target := scroll.X
	switch {
	case precise && !scroll.Scrolling():
		scroll.X = min(max(target+delta, 0), scroll.MaxX)
		c.Invalidate()
		return
	case precise:
		// An ongoing wheel glide must yield to the trackpad's own motion.
		animation = ui.Animation{Duration: time.Nanosecond}
	case scroll.Scrolling():
		// Add rapid wheel notches to the destination while preserving velocity.
		target = min(w.tabScrollTarget, scroll.MaxX)
	}
	w.tabScrollTarget = min(max(target+delta, 0), scroll.MaxX)
	scroll.ScrollTo(w.tabScrollTarget, 0, animation)
	c.Invalidate()
}

func (a *App) queryTabStrip(c *ui.Context, k palette, w *connectionWorkspace) {
	const arrowWidth = 28
	const arrowSpace = 2 * (arrowWidth + 4) // Includes the header gap beside each arrow.
	const scrollStep = 160
	scroll := &w.tabScroll
	overflow := w.tabOverflow
	if overflow && toolbarAction(c.Key("query-tabs-left"), k, "chevron-right", "Scroll query tabs left", k.muted).
		Width(arrowWidth).Rotate(180).Disabled(scroll.X <= 0).Clicked() {
		w.scrollQueryTabs(c, -scrollStep, false)
	}
	selected := a.currentEditor()
	reveal := selected != w.revealedTab
	w.revealedTab = selected
	ui.ScrollHorizontal(c.Key("query-tabs")).TrackScroll(scroll).Scrollbars(false).Grow(1).MinWidth(0).Height(40).Label("Query tabs").
		DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			// Compare against the space available before reserving the arrows,
			// so their own width cannot keep them visible after the tabs fit.
			reserved := float32(0)
			if overflow {
				reserved = arrowSpace
			}
			if next := scroll.MaxX > reserved; next != overflow {
				w.tabOverflow = next
				if next && reveal {
					w.revealedTab = nil
				}
				c.Invalidate()
			}
		}).Children(func() {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			for _, ref := range a.workspaceTabs() {
				active := ref.owner == a && ref.tab == selected
				tab := ref.owner.editorTab(c, k, ref.tab, active)
				if active && reveal {
					tab.ScrollIntoView()
				}
				if tab.Clicked() {
					ref.owner.selectQueryTab(ref.index)
				}
			}
		})
	})
	if overflow && toolbarAction(c.Key("query-tabs-right"), k, "chevron-right", "Scroll query tabs right", k.muted).
		Width(arrowWidth).Disabled(scroll.X >= scroll.MaxX).Clicked() {
		w.scrollQueryTabs(c, scrollStep, false)
	}
}

type workspaceTab struct {
	owner *App
	tab   *queryTab
	index int
}

func (a *App) hasBoundDrafts(name string) bool {
	if len(a.tabs) == 0 {
		return false
	}
	if a.lastConnection != nil && a.lastConnection.Name != name {
		return true
	}
	if a.queryWorkspace != "" && a.queryWorkspace != name {
		return true
	}
	if a.connectionWorkspace != nil {
		for _, tab := range a.tabs {
			for _, record := range a.connectionWorkspace.queries {
				if tab.savedID == record.ID && record.Connection != name {
					return true
				}
			}
		}
	}
	return false
}

func (a *App) workspaceName() string {
	if a.hasConnection() {
		return a.connectionLabel()
	}
	if a.lastConnection != nil {
		return a.lastConnection.Name
	}
	if a.queryWorkspace != "" {
		return a.queryWorkspace
	}
	return "Unassigned"
}

func (a *App) workspaceTabs() []workspaceTab {
	var tabs []workspaceTab
	for _, owner := range a.connectionSessions() {
		for i, tab := range owner.tabs {
			tabs = append(tabs, workspaceTab{owner, tab, i})
		}
	}
	return tabs
}

func (a *App) selectQueryTab(index int) {
	if index < 0 || index >= len(a.tabs) {
		return
	}
	if previous := a.currentEditor(); previous != nil && previous != a.tabs[index] {
		previous.cancelCompletion()
		previous.state.ShowCompletions(-1, nil)
	}
	a.storeQueryView(a.currentEditor())
	a.activateConnection()
	a.activeTab = index
	a.selectQueryCatalog(a.currentEditor())
	a.loadQueryView(a.currentEditor())
	a.query = a.tabs[index].state.Buffer.String()
}

func (a *App) closeQueryTab() {
	if t := a.currentEditor(); t != nil {
		a.closeTab(t)
	}
}

func (a *App) requestCloseTab(tab *queryTab) bool {
	if !tab.unsaved() {
		a.closeTab(tab)
		return true
	}
	w := a.ensureWorkspace()
	w.closeDraft = &workspaceTab{owner: a, tab: tab}
	w.closeDraftError = ""
	w.showCloseDraft = true
	return false
}

func (a *App) closeDraftModal(c *ui.Context, k palette) {
	w := a.ensureWorkspace()
	target := w.closeDraft
	if target == nil {
		return
	}
	if !w.showCloseDraft {
		if !w.queryStoreBusy {
			w.closeDraft = nil
			return
		}
		w.showCloseDraft = true
	}
	ui.Modal(c.Key("close-query-draft"), &w.showCloseDraft, func() {
		ui.Column(c).Width(360).Gap(12).Children(func() {
			ui.Text(c, "Save changes before closing?").FontSize(17).FontWeight(600).TextColor(k.text)
			ui.Text(c, target.tab.name).TextColor(k.muted)
			if w.closeDraftError != "" {
				ui.Text(c, w.closeDraftError).FontSize(11).TextColor(k.danger)
			}
			busy := w.queryStoreBusy
			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "Cancel").Disabled(busy).Clicked() {
					w.closeDraft = nil
				}
				if ui.Button(c, "Discard").Disabled(busy).Clicked() {
					w.closeDraft = nil
					target.owner.closeTab(target.tab)
				}
				if ui.PrimaryButton(c, "Save").Disabled(busy).Clicked() {
					w.closeDraftError = ""
					if target.tab.savedID == "" && target.tab.filePath == "" {
						w.closeDraft = nil
					}
					target.owner.saveQuery(target.tab, func() {
						if w.closeDraft == target {
							w.closeDraft = nil
						}
						if !target.tab.unsaved() {
							target.owner.closeTab(target.tab)
						}
					})
				}
			})
		})
	})
	if !w.showCloseDraft && !w.queryStoreBusy && w.closeDraft == target {
		w.closeDraft = nil
	}
}

func (a *App) closeTab(target *queryTab) {
	index := -1
	for i, t := range a.tabs {
		if t == target {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	selected := a.currentEditor()
	a.storeQueryView(selected)
	a.releaseTabSession(target)
	active := a.connectionWorkspace == nil || a.connectionWorkspace.active == a
	a.tabs = append(a.tabs[:index], a.tabs[index+1:]...)
	if len(a.tabs) > 0 {
		if selected != target {
			for i, t := range a.tabs {
				if t == selected {
					a.activeTab = i
					break
				}
			}
		} else {
			a.activeTab = min(index, len(a.tabs)-1)
		}
		a.query = a.tabs[a.activeTab].state.Buffer.String()
		a.selectQueryCatalog(a.tabs[a.activeTab])
		a.loadQueryView(a.tabs[a.activeTab])
		return
	}
	a.activeTab, a.query = 0, ""
	a.loadQueryView(nil)
	if active {
		remaining := a.workspaceTabs()
		if len(remaining) > 0 {
			next := remaining[len(remaining)-1]
			next.owner.selectQueryTab(next.index)
		}
	}
}

func (a *App) consoleLabel(name string) string {
	if len(a.connectionSessions()) > 1 {
		return name + " · " + a.workspaceName()
	}
	return name
}
