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
	textarea  textarea.Model
	adjHeight int
	adjWidth  int
}

func New() *Model {
	wBuffer, hBuffer := sizeBuffer()

	ti := styles.NewTextArea()
	ti.Placeholder = "git@github.com:ispenttoo/muchtimeonthis.git..."
	ti.Focus()
	ti.SetHeight(hBuffer)
	ti.SetWidth(wBuffer)

	return &Model{
		textarea:  ti,
		adjHeight: hBuffer,
		adjWidth:  wBuffer,
	}
}

func (m *Model) Init() tea.Cmd {
	return textarea.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		wBuffer, hBuffer := sizeBuffer()
		m.textarea.SetWidth(wBuffer)
		m.textarea.SetHeight(hBuffer)
		return m, nil

	case tea.PasteMsg:
		return m, m.updateTextarea(msg)

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, constants.CloneRepoKeyMap.Exit):
			return m, commands.SetState(domain.StateMain)
		case key.Matches(msg, constants.CloneRepoKeyMap.Proceed):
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

func headerView() string {
	// The shared MenuTitle and MenuSubStyle carry vertical margins that other
	// screens use to breathe; this screen gives every row to the textarea, so
	// it lays the two lines flush instead. Derived per render so a palette
	// change re-colors them.
	return lipgloss.JoinVertical(
		lipgloss.Left,
		styles.MenuTitle.Margin(0, 0, 0, 2).Render("Repository Clone"),
		styles.MenuSubStyle.Margin(0, 0, 0, 2).Render("paste repository URLs here"),
	)
}

func footerView() string {
	// MenuHelpStyle's top margin separates the help line on other screens;
	// this screen keeps the footer flush so the textarea gets the row.
	return styles.MenuHelpStyle.Margin(0, 0, 0, 2).Render(
		styles.Help.ShortHelpView(constants.CloneRepoKeyMap.ShortHelp()))
}

func sizeBuffer() (w, h int) {
	headerHeight := lipgloss.Height(headerView())
	footerHeight := lipgloss.Height(footerView())
	return styles.FullContentSize(headerHeight + footerHeight)
}

func (m *Model) View() tea.View {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		headerView(),
		m.textarea.View(),
		footerView(),
	)

	_, height := styles.FullContentSize(0)
	placedContent := lipgloss.PlaceVertical(height, lipgloss.Center, content)
	return tea.NewView(placedContent)
}
