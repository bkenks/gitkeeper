package repolist

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/repomgr"
	"github.com/bkenks/gitkeeper/internal/styles"
)

type Model struct {
	List list.Model
	cfg  config.Config

	// repos are the list's items; sort, showStats and showFullPath are how it
	// orders and labels them this session.
	repos        []domain.Repo
	sort         domain.SortMode
	showStats    bool
	showFullPath bool

	// pull-all progress: streamed one PullResult at a time off pullCh while a
	// progress bar + spinner render below the list.
	pulling   bool
	pullCh    <-chan events.PullResult
	pullDone  int
	pullTotal int
	pulled    int
	skipped   []events.PullResult
	progress  progress.Model
	spinner   spinner.Model
}

// rowDelegate draws a repo as its name over its description.
type rowDelegate struct {
	list.DefaultDelegate
	showStats, showFullPath bool
}

type row struct{ title, description string }

func (r row) Title() string       { return r.title }
func (r row) Description() string { return r.description }
func (r row) FilterValue() string { return r.title }

func (d rowDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	repo := ConvertToRepoType(item)
	d.DefaultDelegate.Render(w, m, index, row{repo.Name, d.describe(repo)})
}

// describe is a row's second line: where the repo is, then any git stats.
func (d rowDelegate) describe(repo domain.Repo) string {
	line := repo.Namespace()
	if d.showFullPath {
		line = repo.AbsPath
	}
	if stats := repo.GitStatsLabel(); d.showStats && stats != "" {
		if line != "" {
			line += "  ·  "
		}
		line += stats
	}
	return line
}

func (m *Model) updateDelegate() {
	m.List.SetDelegate(rowDelegate{styles.NewDelegate(), m.showStats, m.showFullPath})
}

func New(cfg config.Config) *Model {
	w, h := styles.ContentSize(0)
	newList := styles.NewList(
		[]list.Item{},
		styles.NewDelegate(),
		w, h,
	)
	newList.KeyMap.Quit = constants.ListQuit
	newList.AdditionalShortHelpKeys = constants.RepoListKeyMap.ShortHelp
	newList.AdditionalFullHelpKeys = constants.RepoListKeyMap.FullHelp

	sp := spinner.New(spinner.WithSpinner(spinner.Dot))
	sp.Style = lipgloss.NewStyle().Foreground(styles.MainText)

	m := &Model{
		List:     newList,
		progress: styles.NewProgress(),
		spinner:  sp,
	}
	m.SetConfig(cfg)
	m.SetView(cfg.UI)
	m.applySize()
	return m
}

func (m *Model) Init() tea.Cmd { return nil }

// SetConfig replaces the config the list's keybinds and commands use. The view
// settings in it only apply through SetView, since the list changes its own.
func (m *Model) SetConfig(cfg config.Config) { m.cfg = cfg }

// SetView labels and orders the rows by ui. The returned command must be run so
// an active filter recomputes.
func (m *Model) SetView(ui config.UI) tea.Cmd {
	m.showStats, m.showFullPath = ui.ShowStats, ui.ShowFullPath
	m.updateDelegate()
	if mode := domain.ParseSortMode(ui.SortMode); mode != m.sort {
		return m.setSort(mode)
	}
	return nil
}

// setSort reorders the list and names the order in its title, so the active
// sort is visible without opening the help.
func (m *Model) setSort(mode domain.SortMode) tea.Cmd {
	m.sort = mode
	m.List.Title = "Repositories · " + mode.Label()
	cmd := m.SetRepos(m.repos)
	m.List.Select(0)
	return cmd
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.applySize()

	case tea.KeyPressMsg:
		// Suppress repo-action keybinds while the list's filter input has focus —
		// otherwise typing "r" in a search filter triggers a refresh.
		if m.List.FilterState() == list.Filtering {
			break
		}
		// A key bound to a repo action is consumed here: the list has its own
		// meaning for several of them (d/f page forward, g jumps to the top),
		// so forwarding it too would fire both.
		if handled, keyCmds := m.handleKey(msg); handled {
			return m, tea.Batch(keyCmds...)
		}

	case events.PullAllStarted:
		m.pullTotal = msg.Total
		m.pullCh = msg.Results
		cmds = append(cmds, commands.WaitForPullCmd(m.pullCh))

	case events.PullResult:
		m.pullDone++
		if msg.Reason == "" {
			m.pulled++
		} else {
			m.skipped = append(m.skipped, msg)
		}
		cmds = append(cmds, commands.WaitForPullCmd(m.pullCh))

	case events.PullAllDrained:
		pulled, skipped := m.pulled, m.skipped
		m.pulling = false
		m.pullCh = nil
		m.applySize()
		cmds = append(cmds, func() tea.Msg {
			return events.PullAllReposComplete{Pulled: pulled, Skipped: skipped}
		})

	case spinner.TickMsg:
		if m.pulling {
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	m.List, cmd = m.List.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

// handleKey runs the repo-list keybinds, reporting whether msg matched one of
// them along with the commands it produced.
func (m *Model) handleKey(msg tea.KeyPressMsg) (bool, []tea.Cmd) {
	var cmds []tea.Cmd

	switch {
	case key.Matches(msg, constants.RepoListKeyMap.Clone):
		cmds = append(cmds, commands.SetState(domain.StateCloneRepo))

	case key.Matches(msg, constants.RepoListKeyMap.Delete):
		repo := ConvertToRepoType(m.List.SelectedItem())
		if repo.AbsPath == "" {
			break
		}
		cmds = append(cmds, func() tea.Msg { return events.DeleteRequested{Repo: repo} })

	case key.Matches(msg, constants.RepoListKeyMap.Settings):
		cmds = append(cmds, commands.SetState(domain.StateSettings))

	case key.Matches(msg, constants.RepoListKeyMap.Refresh):
		cmds = append(cmds, commands.RefreshReposCmd(m.cfg))

	case key.Matches(msg, constants.RepoListKeyMap.CopyPath):
		cmds = append(cmds, commands.CopyPathCmd(AbsRepoPath(m.List.SelectedItem())))

	case key.Matches(msg, constants.RepoListKeyMap.Keybinds):
		cmds = append(cmds, commands.SetState(domain.StateKeybinds))

	case key.Matches(msg, constants.RepoListKeyMap.Shell):
		repo := ConvertToRepoType(m.List.SelectedItem())
		if repo.AbsPath == "" {
			break
		}
		cmds = append(cmds, recordInteraction(repo.Path), commands.OpenShellCmd(m.cfg.Tools.Shell, repo.AbsPath))

	case key.Matches(msg, constants.RepoListKeyMap.PullAll):
		if m.pulling {
			break // already pulling; ignore repeat presses
		}
		m.pulling = true
		m.pullDone, m.pullTotal, m.pulled = 0, 0, 0
		m.skipped = nil
		m.applySize()
		cmds = append(cmds, commands.PullAllReposCmd(m.cfg), m.spinner.Tick)

	case key.Matches(msg, constants.RepoListKeyMap.RepoConfig):
		repo := ConvertToRepoType(m.List.SelectedItem())
		if repo.AbsPath == "" {
			break
		}
		cmds = append(cmds, func() tea.Msg { return events.OpenRepoSettings{Key: repo.Path} })

	case key.Matches(msg, constants.RepoListKeyMap.ToggleStats):
		m.showStats = !m.showStats
		m.updateDelegate()

	case key.Matches(msg, constants.RepoListKeyMap.CycleSort):
		mode := m.sort.Next()
		cmds = append(cmds, m.setSort(mode), func() tea.Msg { return events.SortModeChanged{Mode: mode} })

	default:
		return m.runKeybind(msg)
	}
	return true, cmds
}

// recordInteraction marks the repo as just used, for the recency sort. It
// returns an error toast if that can't be saved, or nil.
func recordInteraction(key string) tea.Cmd {
	if err := repomgr.SaveInteraction(key); err != nil {
		msg := events.Toast{
			Level: events.ToastError,
			Msg:   fmt.Sprintf("couldn't record recent use: %v", err),
		}
		return func() tea.Msg { return msg }
	}
	return nil
}

// runKeybind runs the custom keybind bound to msg in the selected repo.
func (m *Model) runKeybind(msg tea.KeyPressMsg) (bool, []tea.Cmd) {
	for _, bind := range m.cfg.Keybinds {
		if bind.Keys != msg.Keystroke() && bind.Keys != msg.String() {
			continue
		}
		repo := ConvertToRepoType(m.List.SelectedItem())
		if repo.AbsPath == "" {
			return true, nil
		}
		return true, []tea.Cmd{recordInteraction(repo.Path),
			commands.RunKeybindCmd(m.cfg.Tools.Shell, bind, repo.AbsPath)}
	}
	return false, nil
}

// ReservedKeys lists every key the repo list already answers to, so a custom
// keybind can't shadow one. Keys the list only reads while filtering are left
// out, since custom keybinds don't run then.
func (m *Model) ReservedKeys() []string {
	listKeys := m.List.KeyMap
	bindings := append(constants.RepoListKeyMap.All(),
		listKeys.CursorUp, listKeys.CursorDown, listKeys.NextPage, listKeys.PrevPage,
		listKeys.GoToStart, listKeys.GoToEnd, listKeys.Filter, listKeys.ClearFilter,
		listKeys.ShowFullHelp, listKeys.CloseFullHelp, listKeys.Quit, listKeys.ForceQuit,
	)
	var reserved []string
	for _, binding := range bindings {
		reserved = append(reserved, binding.Keys()...)
	}
	return reserved
}

func (m *Model) View() tea.View {
	if m.pulling {
		return tea.NewView(lipgloss.JoinVertical(lipgloss.Left, m.List.View(), m.pullView()))
	}
	return tea.NewView(m.List.View())
}

// pullView renders the live pull-all progress line: spinner, gradient bar, and
// a running count of repos processed.
func (m *Model) pullView() string {
	pct := 0.0
	if m.pullTotal > 0 {
		pct = float64(m.pullDone) / float64(m.pullTotal)
	}
	label := styles.Subtle(fmt.Sprintf(" %d/%d pulled", m.pullDone, m.pullTotal))
	return "  " + m.spinner.View() + " " + m.progress.ViewAs(pct) + label
}

// applySize lays out the list, leaving a row for the pull-progress line while a
// pull-all is running, and fits the progress bar to the available width.
func (m *Model) applySize() {
	reserved := 0
	if m.pulling {
		reserved = 1
	}
	w, h := styles.ContentSize(reserved)
	m.List.SetSize(w, h)
	m.progress.SetWidth(styles.ProgressBarWidth(w))
}

// Restyle re-applies the current styles after styles.Apply changed them, such
// as new colors saved from settings.
func (m *Model) Restyle() {
	styles.StyleList(&m.List)
	m.updateDelegate()
	m.spinner.Style = lipgloss.NewStyle().Foreground(styles.MainText)
	m.progress = styles.NewProgress()
	m.applySize()
}

// SetRepos replaces the list's repos, in the current sort order. It returns the
// command from list.SetItems, which must be run so the filtered view is
// recomputed when a filter is applied — dropping it leaves the filter phrase set
// but the results empty ("0 results found") after a refresh.
func (m *Model) SetRepos(repos []domain.Repo) tea.Cmd {
	domain.SortRepos(repos, m.sort)
	m.repos = repos
	items := make([]list.Item, len(repos))
	for i, repo := range repos {
		items[i] = repo
	}
	return m.List.SetItems(items)
}
