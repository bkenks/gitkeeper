// Package events holds the messages screens and commands send the app.
package events

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
)

type SetState struct{ State domain.SessionState }

// SettingsChanged carries the config as the submitted settings form left it.
// The fields that screen edits are saved from it.
type SettingsChanged struct{ Config config.Config }

// OpenRepoSettings opens the per-repo settings screen for the given repo key.
type OpenRepoSettings struct {
	Key string
}

// ReposDirChosen carries the repo directory the user entered, as typed.
type ReposDirChosen struct{ Dir string }

// KeybindsChanged replaces the whole custom keybind list (from the keybinds
// screen) and is persisted right away.
type KeybindsChanged struct{ Keybinds []config.Keybind }

// SortModeChanged is emitted when the repo list cycles its sort order, so the
// choice is persisted to config. The list has already reordered itself.
type SortModeChanged struct{ Mode domain.SortMode }

type StartRepoClone struct{ RepoUrls []string }

// CloneRepoExec reports the result of one repo clone.
type CloneRepoExec struct{ Err error }

// DeleteRequested asks to delete Repo, once confirmed if the config says so.
type DeleteRequested struct{ Repo domain.Repo }

// RepoDeleted reports the result of deleting a repo.
type RepoDeleted struct{ Err error }

type ReposRefreshed struct{ Repos []domain.Repo }

type CmdComplete struct{ Err error }

// PullResult reports one repo's `git pull` outcome as it lands. An empty Reason
// means the pull succeeded; otherwise it carries the first line of git's output.
// An empty RepoPath means the pull-all failed before reaching any repo.
type PullResult struct {
	RepoPath string
	Reason   string
}

// PullAllStarted hands the UI the total repo count and the channel that streams
// each PullResult, so the repo list can drain it and drive a progress bar.
type PullAllStarted struct {
	Total   int
	Results <-chan PullResult
}

// PullAllDrained is emitted once the results channel is closed — every repo has
// reported in.
type PullAllDrained struct{}

// PullAllReposComplete is the terminal summary the repo list emits after
// draining every PullResult; the app refreshes and toasts from it.
type PullAllReposComplete struct {
	Pulled  int
	Skipped []PullResult
}

// Summary is the one-line status shown when a pull-all finishes.
func (e PullAllReposComplete) Summary() string {
	if len(e.Skipped) == 0 {
		return fmt.Sprintf("Pulled %d repos.", e.Pulled)
	}
	names := make([]string, 0, len(e.Skipped))
	for _, s := range e.Skipped {
		if s.RepoPath == "" {
			names = append(names, s.Reason)
		} else {
			names = append(names, filepath.Base(s.RepoPath))
		}
	}
	return fmt.Sprintf("Pulled %d, skipped %d: %s",
		e.Pulled, len(e.Skipped), strings.Join(names, ", "))
}

type ToastLevel int

const (
	ToastInfo ToastLevel = iota
	ToastError
)

// Toast asks the app to show a transient status message at the bottom of the screen.
type Toast struct {
	Msg   string
	Level ToastLevel
}

// ToastAnim advances the toast fade state machine (fade-in → hold → fade-out)
// one frame. Emitted by a tea.Tick after Toast fires and reschedules itself
// until the toast has faded out. Seq guards against an old animation driving a
// newer toast — a stale tick (Seq != current) is ignored.
type ToastAnim struct{ Seq int }
