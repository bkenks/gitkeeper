package commands

import (
	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/repomgr"
)

// DeleteRepoCmd removes the repo at absPath, along with any namespace parents
// under baseDir it leaves empty.
func DeleteRepoCmd(baseDir, absPath string) tea.Cmd {
	return func() tea.Msg {
		return events.RepoDeleted{Err: repomgr.Remove(baseDir, absPath)}
	}
}
