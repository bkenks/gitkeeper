package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/styles"
)

// applySettings saves the fields the settings screen edits, brings the running
// app in line with them, and returns to the repo list with a toast reporting
// the outcome.
func (m *ModelManager) applySettings(edited config.Config) tea.Cmd {
	prev := m.cfg.UI
	result := m.saveConfig("settings", func(c *config.Config) {
		c.Behavior, c.UI = edited.Behavior, edited.UI
	}, commands.ToastCmd(events.ToastInfo, "settings saved"))
	return tea.Batch(commands.SetState(domain.StateMain), m.showSettings(prev), result)
}

// showSettings applies the saved UI settings to the repo list, restyling the
// app when the colors changed from prev.
func (m *ModelManager) showSettings(prev config.UI) tea.Cmd {
	ui := m.cfg.UI
	cmds := []tea.Cmd{m.main.SetView(ui)}
	if ui.Colors != prev.Colors {
		if err := ApplyColors(ui.Colors, styles.IsDark); err != nil {
			cmds = append(cmds, commands.ToastCmd(events.ToastError, err.Error()))
		}
		m.main.Restyle()
		m.clones.progress = styles.NewProgress()
	}
	return tea.Batch(cmds...)
}

// ApplyColors styles the app with the base colors for a dark or a light
// terminal background. Invalid colors fall back to the defaults and are
// reported in the returned error.
func ApplyColors(modes config.ColorModes, isDark bool) error {
	mode, colors := "light", modes.Light
	if isDark {
		mode, colors = "dark", modes.Dark
	}
	palette, err := styles.NewPalette(colors.Main, colors.Accent, colors.Gray)
	styles.Apply(palette, isDark)
	if err != nil {
		return fmt.Errorf("%s mode %w", mode, err)
	}
	return nil
}
