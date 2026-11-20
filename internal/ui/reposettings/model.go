// Package reposettings is the per-repo settings screen: the forge a repo is
// linked to and its URL scheme. Submitting the form, or ctrl+s from any field,
// saves it and re-renders the repo's placeholder origin and insteadOf rule; esc
// leaves without saving.
package reposettings

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/styles"
)

type Model struct {
	form    *huh.Form
	fields  []huh.Field
	title   string
	repoKey string
	link    config.RepoLink
}

// New builds the screen for one repo. A repo with no scheme yet starts on the
// config default.
func New(cfg config.Config, repoKey string) *Model {
	link := cfg.Repos[repoKey].Clone()
	if link.Scheme == "" {
		link.Scheme = cfg.Behavior.DefaultProtocol
	}
	link.Scheme = config.NormalizeScheme(link.Scheme)

	m := &Model{
		title:   "Repo Settings · " + repoKey,
		repoKey: repoKey,
		link:    link,
	}
	m.fields = m.forgeFields(cfg.Forges)
	m.form = huh.NewForm(huh.NewGroup(m.fields...)).
		WithKeyMap(styles.FormKeyMap()).WithShowHelp(false).WithTheme(styles.FormTheme)
	m.resize()
	return m
}

// forgeFields edit the repo's forge and scheme, or explain how to add a forge
// when the registry is empty.
func (m *Model) forgeFields(forges []config.Forge) []huh.Field {
	if len(forges) == 0 {
		return []huh.Field{huh.NewNote().Title("Forge").
			Description("No forges registered. Press F on the repo list to add one.")}
	}
	options := make([]huh.Option[string], 0, len(forges)+2)
	for _, forge := range forges {
		options = append(options, huh.NewOption(forge.Name+" ("+forge.Host+")", forge.Name))
	}
	// Keep a forge missing from the registry selectable, so opening the screen
	// doesn't silently relink the repo.
	if m.link.Forge != "" && !slices.ContainsFunc(forges, func(f config.Forge) bool {
		return f.Name == m.link.Forge
	}) {
		options = append(options, huh.NewOption(m.link.Forge+" (not in registry)", m.link.Forge))
	}
	options = append(options, huh.NewOption("none", ""))
	return []huh.Field{
		huh.NewSelect[string]().Title("Forge").Inline(true).
			Description("Where fetch, pull and push go.").
			Options(options...).Value(&m.link.Forge),
		huh.NewSelect[string]().Title("Scheme").Inline(true).
			Options(huh.NewOptions(config.SchemeHTTPS, config.SchemeSSH)...).
			Value(&m.link.Scheme),
	}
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

	switch m.form.State {
	case huh.StateAborted:
		return m, commands.SetState(domain.StateMain)
	case huh.StateCompleted:
		changed := events.RepoSettingsChanged{Key: m.repoKey, Link: m.link.Clone()}
		return m, tea.Batch(
			func() tea.Msg { return changed },
			commands.SetState(domain.StateMain),
		)
	}
	return m, cmd
}

func (m *Model) resize() { m.form = styles.FitForm(m.form, m.title) }

func (m *Model) View() tea.View {
	return tea.NewView(styles.RenderFormScreen(m.title, m.form, styles.SaveKey))
}
