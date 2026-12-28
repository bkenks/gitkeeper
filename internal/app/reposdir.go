package app

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/ui/reposdir"
)

// showMainOrReposDir opens the repo list, or the repo directory prompt in its
// place while the repo directory is unset or missing.
func (m *ModelManager) showMainOrReposDir() tea.Cmd {
	if problem := m.cfg.ValidateRepoRoot(); problem != nil {
		return m.show(domain.StateReposDir, reposdir.New(m.cfg, problem))
	}
	return m.show(domain.StateMain, m.main)
}

// applyReposDir creates and saves the chosen repo directory, then scans it and
// returns to the repo list. $GITKEEPER_REPOS would override the saved value, so
// it is dropped for this session and the user is told to unset it.
func (m *ModelManager) applyReposDir(input string) tea.Cmd {
	dir, err := config.ParseReposDir(input)
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return tea.Batch(m.showMainOrReposDir(),
			commands.ToastCmd(events.ToastError, fmt.Sprintf("couldn't use %s: %v", input, err)))
	}

	notice := commands.ToastCmd(events.ToastInfo, "repos live in "+dir)
	if envDir := os.Getenv(config.ReposEnvVar); envDir != "" {
		_ = os.Unsetenv(config.ReposEnvVar) // Unsetenv only fails on an invalid name.
		notice = commands.ToastCmd(events.ToastError, fmt.Sprintf(
			"saved %s, but $%s=%s overrides it next launch; unset it", dir, config.ReposEnvVar, envDir))
	}
	result := m.saveConfig("repo directory", func(c *config.Config) { c.ReposDir = dir }, notice)
	return tea.Batch(commands.RefreshReposCmd(m.cfg), commands.SetState(domain.StateMain), result)
}
