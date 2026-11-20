package commands

import (
	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/events"
)

// OpenRepoSettingsCmd opens the settings screen for the repo with key.
func OpenRepoSettingsCmd(key string) tea.Cmd {
	return func() tea.Msg { return events.OpenRepoSettings{Key: key} }
}
