package confirm

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/styles"
)

type choice int

const (
	choiceYes choice = iota
	choiceNo
)

type Model struct {
	repo      domain.Repo
	onConfirm tea.Cmd
	cursor    choice
}

// New asks whether to delete repo, running onConfirm if so.
func New(repo domain.Repo, onConfirm tea.Cmd) *Model {
	return &Model{
		repo:      repo,
		onConfirm: onConfirm,
		cursor:    choiceNo, // default to "No" for safety
	}
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	keys := constants.ConfirmKeyMap
	isYes := key.Matches(keyMsg, keys.Activate) && m.cursor == choiceYes
	switch {
	case key.Matches(keyMsg, keys.Left):
		m.cursor = choiceYes
	case key.Matches(keyMsg, keys.Right):
		m.cursor = choiceNo
	case isYes, key.Matches(keyMsg, keys.Proceed):
		return m, tea.Batch(m.onConfirm, commands.SetState(domain.StateMain))
	case key.Matches(keyMsg, keys.Activate, constants.BackKey):
		return m, commands.SetState(domain.StateMain)
	case key.Matches(keyMsg, constants.QuitKey):
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) View() tea.View {
	return tea.NewView(styles.RenderDialog(lipgloss.JoinVertical(
		lipgloss.Center,
		styles.DialogTitleStyle.Render("Delete Repository"),
		styles.DialogSubtitleStyle.Render("Are you sure you want to delete this repository?"),
		styles.DialogRepoPath.Render(m.repo.Path),
		m.buttonRow(),
		"",
		styles.Help.ShortHelpView(constants.ConfirmKeyMap.ShortHelp()),
	)))
}

// buttonRow renders the Yes/No pair, highlighting the one under the cursor.
func (m *Model) buttonRow() string {
	yes, no := styles.UnselectedButton, styles.SelectedButton
	if m.cursor == choiceYes {
		yes, no = no, yes
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, yes.Render("Yes, delete"), no.Render("Cancel"))
}
