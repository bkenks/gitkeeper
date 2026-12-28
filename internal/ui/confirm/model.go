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

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, constants.ConfirmKeyMap.Left):
			m.cursor = choiceYes
		case key.Matches(msg, constants.ConfirmKeyMap.Right):
			m.cursor = choiceNo
		case key.Matches(msg, constants.ConfirmKeyMap.Activate):
			if m.cursor == choiceYes {
				cmds = append(cmds, m.onConfirm)
			}
			cmds = append(cmds, commands.SetState(domain.StateMain))
		case key.Matches(msg, constants.ConfirmKeyMap.Proceed):
			cmds = append(cmds,
				m.onConfirm,
				commands.SetState(domain.StateMain),
			)
		case key.Matches(msg, constants.GlobalKeyMap.Quit):
			return m, tea.Quit
		case key.Matches(msg, constants.ConfirmKeyMap.Exit):
			cmds = append(cmds,
				commands.SetState(domain.StateMain),
			)
		}
	}

	cmd := tea.Batch(cmds...)
	return m, cmd
}

func (m *Model) View() tea.View {

	title := styles.DialogTitleStyle.Render(
		"Delete Repository")

	subtitle := styles.DialogSubtitleStyle.Render(
		"Are you sure you want to delete this repository?")

	repoPath := styles.DialogRepoPath.Render(m.repo.Path)

	buttons := m.buttonRow()

	helpKeys := styles.DialogHelpStyle.Render(
		styles.Help.ShortHelpView(constants.ConfirmKeyMap.ShortHelp()),
	)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		subtitle,
		repoPath,
		buttons,
		"",
		helpKeys,
	)

	renderedDialog := styles.DialogStyle.Render(content)

	width, height := styles.ContentSize(0)
	placedContent := lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		renderedDialog,
	)

	return tea.NewView(placedContent)
}

// buttonRow renders the Yes/No pair, highlighting the one under the cursor.
func (m *Model) buttonRow() string {
	yes, no := "Yes, delete", "Cancel"
	if m.cursor == choiceYes {
		yes = styles.SelectedButton.Render(yes)
		no = styles.UnselectedButton.Render(no)
	} else {
		yes = styles.UnselectedButton.Render(yes)
		no = styles.SelectedButton.Render(no)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, yes, no)
}
