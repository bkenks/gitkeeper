// Package splash is the brief gradient intro shown at launch. It displays the
// gitkeeper wordmark and build version, then auto-dismisses to the repo list (or
// on any keypress) while the initial repo scan runs behind it.
package splash

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/styles"
)

const splashDuration = 1600 * time.Millisecond

type Model struct {
	version string
}

func New(version string) *Model { return &Model{version: version} }

func (m *Model) Init() tea.Cmd {
	return tea.Tick(splashDuration, func(time.Time) tea.Msg {
		return dismissMsg{}
	})
}

// dismissMsg ends the splash after its timer elapses.
type dismissMsg struct{}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyPressMsg, dismissMsg:
		return m, commands.SetState(domain.StateMain)
	}
	return m, nil
}

func (m *Model) View() tea.View {
	return tea.NewView(styles.RenderDialog(lipgloss.JoinVertical(
		lipgloss.Center,
		wordmark(),
		"",
		styles.Subtle("a TUI git repo manager"),
		styles.Subtle(m.version),
	)))
}

// wordmark is the app's name swept from the main color to the accent.
func wordmark() string {
	const name = "gitkeeper"
	colors := lipgloss.Blend1D(len(name), styles.Main, styles.Accent)
	var b strings.Builder
	for i, r := range name {
		b.WriteString(lipgloss.NewStyle().Foreground(colors[i]).Bold(true).Render(string(r)))
	}
	return b.String()
}
