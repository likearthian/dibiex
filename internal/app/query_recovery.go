package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

const queryRecoveryDelay = 400 * time.Millisecond

type recoveredQueryTab struct {
	Connection, Name, SQL, SavedID, FilePath string
	SavedSQLHash                             [sha256.Size]byte
	ID                                       int
	Selected, Active                         bool
}

type queryRecovery struct {
	tabs       []recoveredQueryTab
	timer      *time.Timer
	revision   uint64
	written    uint64
	loading    bool
	writing    bool
	resumeExit func()
}

func (a *App) captureQueryTabs() []recoveredQueryTab {
	w := a.ensureWorkspace()
	var tabs []recoveredQueryTab
	for _, owner := range w.sessions {
		selected := owner.currentEditor()
		if selected == nil {
			continue
		}
		connection := owner.workspaceName()
		start := len(tabs)
		for _, tab := range owner.tabs {
			if tab.tableView != nil {
				continue
			}
			tabs = append(tabs, recoveredQueryTab{
				Connection: connection, Name: tab.name, SQL: tab.sqlDraft(),
				SavedID: tab.savedID, FilePath: tab.filePath, SavedSQLHash: tab.savedSQLHash,
				ID:       tab.id,
				Selected: tab == selected, Active: tab == selected && owner == w.active,
			})
		}
		if len(tabs) > start && selected.tableView != nil {
			tabs[len(tabs)-1].Selected = true
			tabs[len(tabs)-1].Active = owner == w.active
		}
	}
	return tabs
}

func (a *App) restoreQueryTabs(tabs []recoveredQueryTab) {
	w := a.ensureWorkspace()
	var active *App
	var restoredOwners []*App
	for _, saved := range tabs {
		owner := a.queryOwner(saved.Connection)
		if !slices.Contains(restoredOwners, owner) {
			restoredOwners = append(restoredOwners, owner)
		}
		id := saved.ID
		if id <= owner.nextTab {
			id = owner.nextTab + 1
		}
		owner.nextTab = id
		tab := newQueryTab(id, saved.Name, saved.SQL)
		tab.savedID, tab.filePath, tab.savedSQLHash = saved.SavedID, saved.FilePath, saved.SavedSQLHash
		owner.tabs = append(owner.tabs, tab)
		if saved.Selected {
			owner.activeTab = len(owner.tabs) - 1
		}
		if saved.Active {
			active = owner
		}
	}
	for _, owner := range w.sessions {
		if !slices.Contains(restoredOwners, owner) {
			restoredOwners = append(restoredOwners, owner)
		}
		if tab := owner.currentEditor(); tab != nil {
			owner.loadQueryView(tab)
			owner.query = tab.sqlDraft()
		}
	}
	w.sessions = restoredOwners
	if active != nil {
		active.activateConnection()
	}
	a.ensureQueryOwners()
	a.reconcileRecoveredQueries()
}

func queryRecoveryPath() (string, error) {
	path, err := connectionPath()
	return filepath.Join(filepath.Dir(path), "query-session.json"), err
}

func readQueryRecovery(path string) ([]recoveredQueryTab, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tabs []recoveredQueryTab
	if err := json.Unmarshal(data, &tabs); err != nil {
		return nil, err
	}
	return tabs, nil
}

func writeQueryRecovery(path string, tabs []recoveredQueryTab) error {
	data, err := json.Marshal(tabs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return replaceQueryFile(path, data, 0600)
}

func (a *App) loadQueryRecovery() {
	r := a.ensureWorkspace().recovery
	go func() {
		path, err := queryRecoveryPath()
		var tabs []recoveredQueryTab
		if err == nil {
			tabs, err = readQueryRecovery(path)
		}
		a.win.Update(func() {
			r.loading = false
			if err != nil {
				a.reportQueryRecoveryError("Could not restore query tabs", err)
			} else {
				a.restoreQueryTabs(tabs)
				r.tabs = tabs
			}
			a.observeQueryRecovery()
		})
	}()
}

func (a *App) observeQueryRecovery() {
	r := a.ensureWorkspace().recovery
	if r == nil || r.loading || a.closed {
		return
	}
	tabs := a.captureQueryTabs()
	if !slices.Equal(r.tabs, tabs) {
		r.tabs = tabs
		r.revision++
		if r.timer != nil {
			r.timer.Stop()
		}
		revision := r.revision
		r.timer = time.AfterFunc(queryRecoveryDelay, func() {
			a.win.Update(func() {
				if a.closed || r.revision != revision {
					return
				}
				r.timer = nil
				a.writePendingQueryRecovery()
			})
		})
	}
	if r.resumeExit != nil {
		a.writePendingQueryRecovery()
	}
}

func (a *App) flushQueryRecovery(resume func()) bool {
	w := a.ensureWorkspace()
	r := w.recovery
	if r == nil {
		return true
	}
	if r.resumeExit != nil {
		return false
	}
	a.observeQueryRecovery()
	if !r.loading && !r.writing && r.written == r.revision && !w.queryStoreBusy {
		return true
	}
	r.resumeExit = resume
	a.writePendingQueryRecovery()
	return false
}

func (a *App) writePendingQueryRecovery() {
	w := a.ensureWorkspace()
	r := w.recovery
	if r.loading || r.writing {
		return
	}
	if r.resumeExit != nil && w.queryStoreBusy {
		return
	}
	if r.written == r.revision {
		if resume := r.resumeExit; resume != nil {
			r.resumeExit = nil
			resume()
		}
		return
	}
	revision, tabs := r.revision, r.tabs
	r.writing = true
	go func() {
		path, err := queryRecoveryPath()
		if err == nil {
			err = writeQueryRecovery(path, tabs)
		}
		a.win.Update(func() {
			r.writing = false
			if err != nil {
				r.resumeExit = nil
				a.reportQueryRecoveryError("Could not save query tab recovery", err)
				return
			}
			r.written = revision
			a.observeQueryRecovery()
			if !a.closed && r.timer == nil && r.written != r.revision {
				a.writePendingQueryRecovery()
			}
		})
	}()
}

func (a *App) reportQueryRecoveryError(message string, err error) {
	active := a.ensureWorkspace().active
	active.status = fmt.Sprintf("%s: %v", message, err)
	active.pendingToasts = append(active.pendingToasts, ui.Toast{Title: message, Description: err.Error(), Type: "error"})
}

func replaceQueryFile(path string, data []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".dibiex-query-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err = file.Chmod(mode); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
