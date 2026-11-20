// Package reposettings is the per-repo settings screen. It has no settings
// yet, so it shows an under-construction note; submitting it, ctrl+s or esc
// goes back to the repo list.
package reposettings

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/styles"
)

type Model struct {
	form   *huh.Form
	fields []huh.Field
	title  string
}

// New builds the screen for the repo with repoKey.
func New(repoKey string) *Model {
	m := &Model{title: "Repo Settings · " + repoKey}
	m.fields = []huh.Field{
		huh.NewNote().Title("Under construction").
			Description("Per-repo settings will live here. There's nothing to set yet."),
	}
	m.form = huh.NewForm(huh.NewGroup(m.fields...)).
		WithKeyMap(styles.FormKeyMap()).WithShowHelp(false).WithTheme(styles.FormTheme)
	m.resize()
	return m
}

func (m *Model) Init() tea.Cmd { return m.form.Init() }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.form.State != huh.StateNormal {
		return m, nil
	}
	if _, ok := msg.(tea.WindowSizeMsg); ok {
		m.resize()
	}

	var cmd tea.Cmd
	m.form, cmd = styles.UpdateForm(m.form, m.fields, msg)

	if m.form.State != huh.StateNormal {
		return m, commands.SetState(domain.StateMain)
	}
	return m, cmd
}

func (m *Model) resize() { m.form = styles.FitForm(m.form, m.title) }

func (m *Model) View() tea.View {
	return tea.NewView(styles.RenderFormScreen(m.title, m.form, styles.BackKey))
}
