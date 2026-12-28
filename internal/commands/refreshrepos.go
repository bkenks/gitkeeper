package commands

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/repomgr"
)

// RefreshReposCmd scans cfg's repo directory and rebuilds the repo list.
func RefreshReposCmd(cfg config.Config) tea.Cmd {
	return func() tea.Msg {
		found, err := repomgr.List(cfg)
		if err != nil {
			return events.Toast{Level: events.ToastError, Msg: fmt.Sprintf("scan failed: %v", err)}
		}
		return events.ReposRefreshed{Repos: found}
	}
}
