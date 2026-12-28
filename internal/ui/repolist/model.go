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
	if repo, ok := item.(domain.Repo); ok {
		d.DefaultDelegate.Render(w, m, index, row{repo.Name, d.describe(repo)})
	}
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
	m := &Model{
		List:    styles.NewList(0, 0),
		cfg:     cfg,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot)),
	}
	m.List.AdditionalShortHelpKeys = constants.RepoListKeyMap.ShortHelp
	m.List.AdditionalFullHelpKeys = constants.RepoListKeyMap.FullHelp
	m.SetView(cfg.UI)
	m.Restyle()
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
	var cmd, listCmd tea.Cmd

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
		if handled, keyCmd := m.handleKey(msg); handled {
			return m, keyCmd
		}

	case events.PullAllStarted:
		m.pullTotal = msg.Total
		m.pullCh = msg.Results
		cmd = commands.WaitForPullCmd(m.pullCh)

	case events.PullResult:
		m.pullDone++
		if msg.Reason != "" {
			m.skipped = append(m.skipped, msg)
		}
		cmd = commands.WaitForPullCmd(m.pullCh)

	case events.PullAllDrained:
		done := events.PullAllReposComplete{Pulled: m.pullDone - len(m.skipped), Skipped: m.skipped}
		m.pulling = false
		m.pullCh = nil
		m.applySize()
		cmd = func() tea.Msg { return done }

	case spinner.TickMsg:
		if m.pulling {
			m.spinner, cmd = m.spinner.Update(msg)
		}
	}

	m.List, listCmd = m.List.Update(msg)
	return m, tea.Batch(cmd, listCmd)
}

// selectedRepo returns the repo under the cursor, or false when there is none.
func (m *Model) selectedRepo() (domain.Repo, bool) {
	repo, ok := m.List.SelectedItem().(domain.Repo)
	return repo, ok
}

// handleKey runs the repo-list keybinds, reporting whether msg matched one of
// them along with the command it produced.
func (m *Model) handleKey(msg tea.KeyPressMsg) (bool, tea.Cmd) {
	keys := constants.RepoListKeyMap
	repo, hasRepo := m.selectedRepo()

	switch {
	case key.Matches(msg, keys.Clone):
		return true, commands.SetState(domain.StateCloneRepo)
	case key.Matches(msg, keys.Settings):
		return true, commands.SetState(domain.StateSettings)
	case key.Matches(msg, keys.Keybinds):
		return true, commands.SetState(domain.StateKeybinds)
	case key.Matches(msg, keys.Refresh):
		return true, commands.RefreshReposCmd(m.cfg)
	case key.Matches(msg, keys.CopyPath):
		return true, commands.CopyPathCmd(repo.AbsPath)
	case key.Matches(msg, keys.PullAll):
		return true, m.startPull()
	case key.Matches(msg, keys.ToggleStats):
		m.showStats = !m.showStats
		m.updateDelegate()
		return true, nil
	case key.Matches(msg, keys.CycleSort):
		mode := m.sort.Next()
		return true, tea.Batch(m.setSort(mode),
			func() tea.Msg { return events.SortModeChanged{Mode: mode} })

	case key.Matches(msg, keys.Delete, keys.RepoConfig, keys.Shell) && !hasRepo:
		return true, nil
	case key.Matches(msg, keys.Delete):
		return true, func() tea.Msg { return events.DeleteRequested{Repo: repo} }
	case key.Matches(msg, keys.RepoConfig):
		return true, func() tea.Msg { return events.OpenRepoSettings{Key: repo.Path} }
	case key.Matches(msg, keys.Shell):
		return true, tea.Batch(recordInteraction(repo.Path),
			commands.OpenShellCmd(m.cfg.Tools.Shell, repo.AbsPath))
	}

	for _, bind := range m.cfg.Keybinds {
		if bind.Keys != msg.Keystroke() && bind.Keys != msg.String() {
			continue
		}
		if !hasRepo {
			return true, nil
		}
		return true, tea.Batch(recordInteraction(repo.Path),
			commands.RunKeybindCmd(m.cfg.Tools.Shell, bind, repo.AbsPath))
	}
	return false, nil
}

// startPull begins a pull-all, unless one is already running.
func (m *Model) startPull() tea.Cmd {
	if m.pulling {
		return nil
	}
	m.pulling = true
	m.pullDone, m.pullTotal, m.skipped = 0, 0, nil
	m.applySize()
	return tea.Batch(commands.PullAllReposCmd(m.cfg), m.spinner.Tick)
}

// recordInteraction marks the repo as just used, for the recency sort. It
// returns an error toast if that can't be saved, or nil.
func recordInteraction(key string) tea.Cmd {
	if err := repomgr.SaveInteraction(key); err != nil {
		return commands.ToastCmd(events.ToastError, fmt.Sprintf("couldn't record recent use: %v", err))
	}
	return nil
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

// Restyle applies the current styles, which styles.Apply changes when new
// colors are saved from settings.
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
