package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const maxSQLFileBytes = 4 << 20

type savedQuery struct{ ID, Name, SQL, Connection string }
type queryNameDialog struct {
	tab                      *queryTab
	savedID, name, errorText string
	done                     func()
}

func queryLibraryPath() (string, error) {
	path, err := connectionPath()
	return filepath.Join(filepath.Dir(path), "queries.json"), err
}

func readQueryLibrary(path string) ([]savedQuery, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 32<<20+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 32<<20 {
		return nil, fmt.Errorf("saved query library exceeds 32 MiB")
	}
	var records []savedQuery
	err = json.Unmarshal(data, &records)
	if err == nil {
		err = validateQueryLibrary(records)
	}
	return records, err
}

func validateQueryLibrary(records []savedQuery) error {
	ids := map[string]bool{}
	for _, record := range records {
		if record.ID == "" || ids[record.ID] || validQueryName(record.Name) != nil || strings.TrimSpace(record.Connection) == "" || !utf8.ValidString(record.SQL) || strings.ContainsRune(record.SQL, 0) {
			return fmt.Errorf("saved query library contains an invalid or duplicate entry")
		}
		ids[record.ID] = true
	}
	return nil
}

func writeQueryLibrary(path string, records []savedQuery) error {
	if err := validateQueryLibrary(records); err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > 32<<20 {
		return fmt.Errorf("saved query library exceeds 32 MiB")
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "queries-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func validQueryName(name string) error {
	if strings.TrimSpace(name) == "" || !utf8.ValidString(name) || strings.ContainsAny(name, "\x00\r\n") || len(name) > 200 {
		return fmt.Errorf("enter a query name of 1–200 bytes")
	}
	return nil
}

func (a *App) loadQueries() {
	w := a.ensureWorkspace()
	w.queryStoreBusy = true
	go func() {
		path, err := queryLibraryPath()
		var records []savedQuery
		if err == nil {
			records, err = readQueryLibrary(path)
		}
		a.win.Update(func() {
			if a.closed {
				return
			}
			defer a.observeQueryRecovery()
			w.queryStoreBusy = false
			w.queriesLoaded = true
			if err != nil {
				w.queryLibraryUnavailable = true
				a.status = "Could not load saved queries: " + err.Error()
				return
			}
			w.queries = records
			a.ensureQueryOwners()
			a.reconcileRecoveredQueries()
		})
	}()
}

func (a *App) ensureQueryOwners() {
	w := a.ensureWorkspace()
	for _, record := range w.queries {
		a.queryOwner(record.Connection)
	}
	for _, owner := range w.sessions {
		if owner.client != nil || owner.queryWorkspace == "" {
			continue
		}
		for _, saved := range a.connections {
			if saved.Name == owner.queryWorkspace {
				copy := saved
				owner.lastConnection = &copy
				break
			}
		}
	}
}

func (a *App) queryOwner(connection string) *App {
	w := a.ensureWorkspace()
	for _, owner := range w.sessions {
		if owner.workspaceName() == connection {
			return owner
		}
	}
	owner := &App{connectionWorkspace: w, win: a.win, version: a.version, queryWorkspace: connection, hideResults: true, showFiles: true,
		selected: -1, connections: a.connections, connectionStoreBusy: a.connectionStoreBusy}
	w.sessions = append(w.sessions, owner)
	return owner
}

func (a *App) reconcileRecoveredQueries() {
	w := a.ensureWorkspace()
	if !w.queriesLoaded || w.queryLibraryUnavailable {
		return
	}
	byID := make(map[string]savedQuery, len(w.queries))
	for _, record := range w.queries {
		byID[record.ID] = record
	}
	for _, ref := range a.workspaceTabs() {
		tab := ref.tab
		if tab.savedID == "" {
			continue
		}
		if record, ok := byID[tab.savedID]; ok && record.Connection == ref.owner.workspaceName() {
			tab.name, tab.savedSQLHash = record.Name, sha256.Sum256([]byte(record.SQL))
		} else {
			tab.savedID = ""
		}
	}
}

func (a *App) queryRecords() []savedQuery {
	var records []savedQuery
	for _, q := range a.ensureWorkspace().queries {
		if q.Connection == a.workspaceName() {
			records = append(records, q)
		}
	}
	return records
}

func (a *App) updateQueries(records []savedQuery, done func()) {
	w := a.ensureWorkspace()
	if w.queryStoreBusy || a.win == nil {
		return
	}
	w.queryStoreBusy = true
	go func() {
		path, err := queryLibraryPath()
		if err == nil {
			err = writeQueryLibrary(path, records)
		}
		a.win.Update(func() {
			if a.closed {
				return
			}
			defer a.observeQueryRecovery()
			w.queryStoreBusy = false
			if err != nil {
				a.reportQuerySaveError(err)
				return
			}
			w.queries = records
			if done != nil {
				done()
			}
		})
	}()
}

func (a *App) saveQueryDialog(tab *queryTab) {
	a.saveQuery(tab, nil)
}

func (a *App) saveQuery(tab *queryTab, done func()) {
	if tab == nil || tab.tableView != nil {
		return
	}
	w := a.ensureWorkspace()
	if w.queryStoreBusy {
		return
	}
	a.activateConnection()
	if tab.filePath != "" {
		a.saveOpenedSQLFile(tab, done)
		return
	}
	a.queryName = queryNameDialog{tab: tab, savedID: tab.savedID, name: tab.name, done: done}
	if tab.savedID != "" {
		a.commitQueryName()
		return
	}
	a.showQueryName = true
}

func (a *App) renameSavedQuery(record savedQuery) {
	a.activateConnection()
	a.queryName = queryNameDialog{savedID: record.ID, name: record.Name}
	a.showQueryName = true
}

func (a *App) commitQueryName() {
	draft := a.queryName
	draft.name = strings.TrimSpace(draft.name)
	if err := validQueryName(draft.name); err != nil {
		a.reportQuerySaveError(err)
		return
	}
	w := a.ensureWorkspace()
	if w.queryLibraryUnavailable {
		a.reportQuerySaveError(fmt.Errorf("the saved query library could not be loaded"))
		return
	}
	var sql string
	if draft.tab != nil {
		sql = draft.tab.sqlDraft()
	}
	records := append([]savedQuery(nil), w.queries...)
	for _, q := range records {
		if q.Connection == a.workspaceName() && q.Name == draft.name && q.ID != draft.savedID {
			a.reportQuerySaveError(fmt.Errorf("a saved query already has this name"))
			return
		}
	}
	id := draft.savedID
	if id == "" {
		id = rand.Text()
	}
	found := false
	for i := range records {
		if records[i].ID == id {
			if records[i].Connection != a.workspaceName() {
				a.reportQuerySaveError(fmt.Errorf("the saved query belongs to another connection"))
				return
			}
			records[i].Name = draft.name
			if draft.tab != nil {
				records[i].SQL = sql
			}
			found = true
			break
		}
	}
	if !found {
		if draft.tab == nil {
			a.queryName.errorText = "Saved query no longer exists"
			return
		}
		records = append(records, savedQuery{ID: id, Name: draft.name, SQL: sql, Connection: a.workspaceName()})
	}
	a.updateQueries(records, func() {
		for _, owner := range w.sessions {
			for _, tab := range owner.tabs {
				if tab.savedID == id || tab == draft.tab {
					tab.savedID, tab.name = id, draft.name
					if draft.tab != nil {
						tab.savedSQLHash = sha256.Sum256([]byte(sql))
					}
				}
			}
		}
		a.showQueryName = false
		a.status = "Query saved · " + draft.name
		if draft.done != nil {
			draft.done()
		}
	})
}

func (a *App) removeSavedQuery(record savedQuery) {
	var records []savedQuery
	for _, q := range a.ensureWorkspace().queries {
		if q.ID != record.ID {
			records = append(records, q)
		}
	}
	a.updateQueries(records, func() {
		for _, owner := range a.connectionSessions() {
			for _, tab := range owner.tabs {
				if tab.savedID == record.ID {
					tab.savedID = ""
				}
			}
		}
		a.status = "Saved query removed · " + record.Name
	})
}

func (a *App) openSavedQuery(record savedQuery) {
	for i, tab := range a.tabs {
		if tab.savedID == record.ID {
			a.selectQueryTab(i)
			return
		}
	}
	a.activateConnection()
	a.addQuery(record.SQL)
	tab := a.currentEditor()
	tab.name, tab.savedID = record.Name, record.ID
	tab.savedSQLHash = sha256.Sum256([]byte(record.SQL))
}

func (a *App) reportQuerySaveError(err error) {
	w := a.ensureWorkspace()
	if a.showQueryName {
		a.queryName.errorText = err.Error()
	} else if w.closeDraft != nil {
		w.closeDraftError = err.Error()
	} else {
		a.pendingToasts = append(a.pendingToasts, ui.Toast{Title: "Could not save query", Description: err.Error(), Type: "error"})
	}
	a.status = "Could not save query: " + err.Error()
}

func (a *App) queryNameModal(c *ui.Context, k palette) {
	ui.Modal(c.Key("query-name-dialog"), &a.showQueryName, func() {
		ui.Column(c).Width(340).Gap(12).Children(func() {
			title := "Save query"
			if a.queryName.tab == nil {
				title = "Rename saved query"
			}
			ui.Text(c, title).FontSize(17).FontWeight(600).TextColor(k.text)
			connectionField(c, k, "Query name", &a.queryName.name, false)
			if a.queryName.errorText != "" {
				ui.Text(c, a.queryName.errorText).FontSize(11).TextColor(k.danger)
			}
			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				busy := a.ensureWorkspace().queryStoreBusy
				if ui.Button(c, "Cancel").Disabled(busy).Clicked() {
					a.showQueryName = false
					a.queryName.done = nil
				}
				if ui.PrimaryButton(c, "Save").Label("Save query name").Disabled(busy).Clicked() {
					a.commitQueryName()
				}
			})
		})
	})
}

func readSQLFile(path string) (string, error) {
	sql, _, err := readSQLFileContents(path)
	return sql, err
}

const sqlFileBOM = "\ufeff"

func readSQLFileContents(path string) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSQLFileBytes+1))
	if err != nil {
		return "", false, err
	}
	if len(data) > maxSQLFileBytes {
		return "", false, fmt.Errorf("SQL files must be at most 4 MiB")
	}
	contents, hasBOM := strings.CutPrefix(string(data), sqlFileBOM)
	if !utf8.ValidString(contents) || strings.ContainsRune(contents, 0) {
		return "", false, fmt.Errorf("SQL files must contain UTF-8 text without NUL")
	}
	return contents, hasBOM, nil
}

func (a *App) openSQLFile() {
	if a.win == nil {
		return
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: "Open SQL file", Filters: []mygo.FileFilter{{Name: "SQL files", Extensions: []string{"sql"}}, {Name: "All files", Extensions: []string{"*"}}}})
	if err != nil {
		a.status = err.Error()
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	go func() {
		resolved, err := filepath.EvalSymlinks(path)
		var sql string
		if err == nil {
			sql, err = readSQLFile(resolved)
		}
		a.win.Update(func() {
			if a.closed {
				return
			}
			if err != nil {
				a.status = "Could not open SQL file: " + err.Error()
				return
			}
			a.activateConnection()
			for i, tab := range a.tabs {
				if tab.filePath == resolved {
					a.selectQueryTab(i)
					return
				}
			}
			a.addQuery(sql)
			tab := a.currentEditor()
			tab.name, tab.filePath = filepath.Base(path), resolved
			tab.savedSQLHash = sha256.Sum256([]byte(sql))
			a.status = "Opened SQL file · " + filepath.Base(path)
		})
	}()
}

func (a *App) saveOpenedSQLFile(tab *queryTab, done func()) {
	w := a.ensureWorkspace()
	path, sql, original := tab.filePath, tab.sqlDraft(), tab.savedSQLHash
	w.queryStoreBusy = true
	go func() {
		err := writeOpenedSQLFile(path, sql, original)
		a.win.Update(func() {
			defer a.observeQueryRecovery()
			w.queryStoreBusy = false
			if err != nil {
				a.reportQuerySaveError(err)
				return
			}
			tab.savedSQLHash = sha256.Sum256([]byte(sql))
			a.status = "SQL file saved · " + tab.name
			if done != nil {
				done()
			}
		})
	}()
}

func writeOpenedSQLFile(path, sql string, original [sha256.Size]byte) error {
	if len(sql) > maxSQLFileBytes || !utf8.ValidString(sql) || strings.ContainsRune(sql, 0) {
		return fmt.Errorf("SQL files must contain UTF-8 text without NUL and be at most 4 MiB")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("the SQL file path no longer points to a regular file")
	}
	current, hasBOM, err := readSQLFileContents(path)
	if err != nil {
		return err
	}
	if current == sql {
		return nil
	}
	if sha256.Sum256([]byte(current)) != original {
		return fmt.Errorf("the SQL file changed on disk; your draft is still open")
	}
	if hasBOM {
		sql = sqlFileBOM + sql
		if len(sql) > maxSQLFileBytes {
			return fmt.Errorf("SQL files must be at most 4 MiB")
		}
	}
	return replaceQueryFile(path, []byte(sql), info.Mode().Perm())
}
