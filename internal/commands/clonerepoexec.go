package commands

import (
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/repomgr"
)

// CloneReposExecCmd runs `git clone <url> <repos>/<namespace>/<repo>` for each
// repo via tea.ExecProcess, so git can prompt for credentials with the
// terminal attached. The clone's origin is left exactly as git set it.
func CloneReposExecCmd(clones []repomgr.Clone) tea.Cmd {
	var cmds []tea.Cmd
	baseDir := cfg().RepoRoot()

	for _, clone := range clones {
		dest := repomgr.RepoDir(baseDir, clone.Key)
		cmds = append(cmds, tea.ExecProcess(
			exec.Command("git", "clone", clone.URL, dest),
			func(err error) tea.Msg {
				return events.CloneRepoExec{Clone: clone, Err: err}
			},
		))
	}

	return tea.Batch(cmds...)
}
