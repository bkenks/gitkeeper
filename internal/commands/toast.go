package commands

import (
	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/events"
)

// ToastCmd shows msg in the footer.
func ToastCmd(level events.ToastLevel, msg string) tea.Cmd {
	return func() tea.Msg { return events.Toast{Msg: msg, Level: level} }
}
