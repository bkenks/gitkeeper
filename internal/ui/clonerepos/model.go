package clonerepos

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/styles"
)

type Model struct {
	textarea textarea.Model
}

func New() *Model {
	m := &Model{textarea: styles.NewTextArea()}
	m.textarea.Placeholder = "git@github.com:ispenttoo/muchtimeonthis.git..."
	m.textarea.Focus()
	m.resize()
	return m
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize()
		return m, nil

	case tea.PasteMsg:
		return m, m.updateTextarea(msg)

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, constants.BackKey):
			return m, commands.SetState(domain.StateMain)
		case key.Matches(msg, constants.CloneKey):
			urls := strings.Split(strings.TrimSpace(m.textarea.Value()), "\n")
			return m, func() tea.Msg { return events.StartRepoClone{RepoUrls: urls} }
		}
		return m, m.updateTextarea(msg)
	}

	return m, nil
}

func (m *Model) updateTextarea(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	return cmd
}

// headerView and footerView leave out the vertical margins other screens have,
// so the textarea gets every row.
func headerView() string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		styles.MenuTitle.Margin(0, 0, 0, 2).Render("Repository Clone"),
		lipgloss.NewStyle().Foreground(styles.Muted).MarginLeft(2).Render("paste repository URLs here"),
	)
}

func footerView() string {
	help := styles.Help.ShortHelpView([]key.Binding{constants.CloneKey, constants.BackKey})
	return lipgloss.NewStyle().MarginLeft(2).Render(help)
}

// resize gives the textarea the space left between the header and the footer.
func (m *Model) resize() {
	width, height := styles.FullContentSize(lipgloss.Height(headerView()) + lipgloss.Height(footerView()))
	m.textarea.SetWidth(width)
	m.textarea.SetHeight(height)
}

func (m *Model) View() tea.View {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		headerView(),
		m.textarea.View(),
		footerView(),
	)

	_, height := styles.FullContentSize(0)
	return tea.NewView(lipgloss.PlaceVertical(height, lipgloss.Center, content))
}
