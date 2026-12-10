package app

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"
)

type updateState struct {
	ctx       context.Context
	cancel    context.CancelFunc
	timer     *time.Timer
	busy      bool
	installed bool
}

func (a *App) startUpdateChecks() {
	state := &a.ensureWorkspace().updates
	state.ctx, state.cancel = context.WithCancel(context.Background())
	a.scheduleUpdateCheck(10 * time.Second)
}

func (a *App) stopUpdateChecks() {
	state := &a.ensureWorkspace().updates
	if state.cancel != nil {
		state.cancel()
	}
	if state.timer != nil {
		state.timer.Stop()
	}
}

func (a *App) scheduleUpdateCheck(delay time.Duration) {
	state := &a.ensureWorkspace().updates
	if state.timer != nil {
		state.timer.Stop()
	}
	state.timer = time.AfterFunc(delay, func() {
		mygo.RunOnMain(func() {
			if state.ctx.Err() == nil {
				a.checkForUpdates(false)
			}
		})
	})
}

func (a *App) checkForUpdates(manual bool) {
	state := &a.ensureWorkspace().updates
	if state.ctx == nil || state.ctx.Err() != nil || state.busy {
		return
	}
	if state.installed {
		if manual {
			a.confirmUpdateRestart()
		}
		return
	}
	state.busy = true
	go func() {
		ctx, cancel := context.WithTimeout(state.ctx, 30*time.Second)
		defer cancel()
		update, err := mygo.Updater.Check(ctx)
		a.win.Update(func() {
			state.busy = false
			if state.ctx.Err() != nil {
				return
			}
			if !errors.Is(err, mygo.ErrUpdatesDisabled) {
				a.scheduleUpdateCheck(24 * time.Hour)
			}
			switch {
			case update != nil:
				a.offerUpdate(update)
			case !manual:
			case errors.Is(err, mygo.ErrUpdatesDisabled):
				a.updateMessage("Updates are unavailable for this installation.", "Use an updater-enabled dibiex release installed in a writable location.")
			case err != nil:
				a.updateMessage("Could not check for updates.", err.Error())
			default:
				a.updateMessage("dibiex is up to date.", "")
			}
		})
	}()
}

func (a *App) offerUpdate(update *mygo.Update) {
	state := &a.ensureWorkspace().updates
	state.busy = true
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.win, Title: "dibiex Updates", Message: "Version " + update.Version + " is available.",
		Detail: update.Notes, Buttons: []string{"Later", "Install Update"},
	})
	if err != nil || answer.Button != 1 || state.ctx.Err() != nil {
		state.busy = false
		return
	}
	active := a.ensureWorkspace().active
	active.status = "Installing dibiex " + update.Version + "…"
	go func() {
		ctx, cancel := context.WithTimeout(state.ctx, 10*time.Minute)
		defer cancel()
		err := update.Install(ctx, nil)
		a.win.Update(func() {
			state.busy = false
			if state.ctx.Err() != nil {
				return
			}
			if err != nil {
				a.ensureWorkspace().active.status = "Update installation failed"
				a.updateMessage("Could not install the update.", err.Error())
				return
			}
			state.installed = true
			a.ensureWorkspace().active.status = "Update installed. Restart to use dibiex " + update.Version + "."
			a.confirmUpdateRestart()
		})
	}()
}

func (a *App) confirmUpdateRestart() {
	if a.updateWorkInProgress() {
		a.updateMessage("The update is ready.", "Finish active database work and choose Restart to Update from the main menu.")
		return
	}
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.win, Title: "dibiex Updates", Message: "Restart dibiex to finish updating?",
		Detail:  "Commit or roll back any open transactions before restarting. Restarting closes connections and clears results, including pinned results.",
		Buttons: []string{"Later", "Restart Now"},
	})
	if err == nil && answer.Button == 1 {
		a.restartForUpdate()
	}
}

func (a *App) restartForUpdate() {
	if a.updateWorkInProgress() {
		a.updateMessage("The update is ready.", "Finish active database work and choose Restart to Update from the main menu.")
		return
	}
	// Retry the relaunch itself after recovery writes complete. MyGo cancels
	// the relaunch if its quit event is prevented.
	if a.flushQueryRecovery(a.restartForUpdate) {
		mygo.App.Relaunch()
	}
}

func (a *App) updateWorkInProgress() bool {
	for _, session := range a.connectionSessions() {
		if session.busy || session.connecting ||
			session.resultExport != nil && session.resultExport.busy ||
			session.tableAction != nil && session.tableAction.busy ||
			session.tableData != nil && session.tableData.busy ||
			session.tableDesigner != nil && session.tableDesigner.cancel != nil {
			return true
		}
		for _, tab := range session.tabs {
			if tab.execution.running {
				return true
			}
		}
	}
	return false
}

func (a *App) updateMessage(message, detail string) {
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.win, Title: "dibiex Updates", Message: message, Detail: detail,
	})
}
