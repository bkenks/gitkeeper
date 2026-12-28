package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/keybind"
	"github.com/bkenks/gitkeeper/internal/styles"
	"github.com/bkenks/gitkeeper/internal/ui/clonerepos"
	"github.com/bkenks/gitkeeper/internal/ui/confirm"
	"github.com/bkenks/gitkeeper/internal/ui/keybinds"
	"github.com/bkenks/gitkeeper/internal/ui/repolist"
	"github.com/bkenks/gitkeeper/internal/ui/reposettings"
	"github.com/bkenks/gitkeeper/internal/ui/settings"
	"github.com/bkenks/gitkeeper/internal/ui/splash"
)

// ModelManager is the root model: it owns the config, passes messages to the
// active screen and draws the footer under it.
type ModelManager struct {
	cfg config.Config

	// main outlives the other screens, which are built each time they open.
	main   *repolist.Model
	state  domain.SessionState
	active tea.Model

	clones cloneBatch
	toast  toast
}

func New(cfg config.Config, version string) *ModelManager {
	return &ModelManager{
		cfg:    cfg,
		main:   repolist.New(cfg),
		state:  domain.StateSplash,
		active: splash.New(version),
		clones: cloneBatch{progress: styles.NewProgress()},
	}
}

func (m *ModelManager) Init() tea.Cmd {
	cmds := []tea.Cmd{m.active.Init()}
	if m.cfg.ValidateRepoRoot() == nil {
		cmds = append(cmds, commands.RefreshReposCmd(m.cfg))
	}
	warnings := append(slices.Clone(m.cfg.Warnings), m.keybindClashes()...)
	if len(warnings) > 0 {
		cmds = append(cmds, commands.ToastCmd(events.ToastError, strings.Join(warnings, "; ")))
	}
	return tea.Batch(cmds...)
}

func (m *ModelManager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	appCmd := m.handleEvent(msg)

	var listCmd, screenCmd tea.Cmd
	if m.state != domain.StateMain && !isInput(msg) {
		_, listCmd = m.main.Update(msg)
	}
	m.active, screenCmd = m.active.Update(msg)
	return m, tea.Batch(appCmd, listCmd, screenCmd)
}

// isInput reports whether msg is typed or pasted by the user, which only the
// active screen may see. Everything else also reaches the repo list, which
// outlives the other screens: a resize, pull-all progress, a filter result.
func isInput(msg tea.Msg) bool {
	switch msg.(type) {
	case tea.KeyMsg, tea.PasteMsg:
		return true
	}
	return false
}

// handleEvent acts on the messages meant for the app rather than a screen.
func (m *ModelManager) handleEvent(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		constants.WindowSize = msg

	case events.SetState:
		switch msg.State {
		case domain.StateMain:
			return m.showMainOrReposDir()
		case domain.StateCloneRepo:
			return m.show(msg.State, clonerepos.New())
		case domain.StateSettings:
			return m.show(msg.State, settings.New(m.cfg))
		case domain.StateKeybinds:
			return m.show(msg.State, keybinds.New(m.cfg, m.main.ReservedKeys()))
		}
	case events.OpenRepoSettings:
		return m.show(domain.StateRepoSettings, reposettings.New(msg.Key))
	case events.DeleteRequested:
		deleteRepo := commands.DeleteRepoCmd(m.cfg.RepoRoot(), msg.Repo.AbsPath)
		if !m.cfg.Behavior.ConfirmDelete {
			return deleteRepo
		}
		return m.show(domain.StateConfirmDelete, confirm.New(msg.Repo, deleteRepo))

	case events.StartRepoClone:
		return m.startClones(msg.RepoUrls)
	case events.CloneRepoExec:
		return m.finishClone(msg.Err)

	case events.SettingsChanged:
		return m.applySettings(msg.Config)
	case events.ReposDirChosen:
		return m.applyReposDir(msg.Dir)
	case events.KeybindsChanged:
		return m.saveConfig("keybinds", func(c *config.Config) { c.Keybinds = msg.Keybinds },
			commands.ToastCmd(events.ToastInfo, "keybinds saved"))
	case events.SortModeChanged:
		return m.saveConfig("sort order", func(c *config.Config) { c.UI.SortMode = msg.Mode },
			commands.ToastCmd(events.ToastInfo, "sorted by "+msg.Mode.Label()))

	case events.ReposRefreshed:
		return m.main.SetRepos(msg.Repos)
	case events.RepoDeleted:
		result := commands.ToastCmd(events.ToastInfo, "repo deleted")
		if msg.Err != nil {
			result = commands.ToastCmd(events.ToastError, fmt.Sprintf("delete failed: %v", msg.Err))
		}
		return tea.Batch(result, commands.RefreshReposCmd(m.cfg))
	case events.PullAllReposComplete:
		return tea.Batch(commands.RefreshReposCmd(m.cfg),
			commands.ToastCmd(events.ToastInfo, msg.Summary()))
	case events.CmdComplete:
		var failed tea.Cmd
		if msg.Err != nil {
			failed = commands.ToastCmd(events.ToastError, fmt.Sprintf("command failed: %v", msg.Err))
		}
		return tea.Batch(failed, commands.RefreshReposCmd(m.cfg))

	case events.Toast:
		return m.toast.show(msg)
	case events.ToastAnim:
		return m.toast.animate(msg)
	}
	return nil
}

// show makes screen the active one.
func (m *ModelManager) show(state domain.SessionState, screen tea.Model) tea.Cmd {
	m.state, m.active = state, screen
	return screen.Init()
}

func (m *ModelManager) View() tea.View {
	active := m.active.View()
	// The clone screen renders full-bleed; everything else keeps DocStyle's
	// generous vertical margins.
	doc := styles.DocStyle
	if m.state == domain.StateCloneRepo {
		doc = styles.FullDocStyle
	}
	// The footer region is a single reserved line (FooterReservedLines). A clone
	// batch in flight owns it — showing a live gradient bar between the per-repo
	// terminal handovers — otherwise it's the toast line.
	footer := cmp.Or(m.clones.view(), m.toast.view())
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, doc.Render(active.Content), footer))
	v.AltScreen = true
	if cursor := active.Cursor; cursor != nil {
		v.Cursor = cursor
		v.Cursor.X += doc.GetMarginLeft()
		v.Cursor.Y += doc.GetMarginTop()
	}
	return v
}

// saveConfig applies change to the config file, re-read first so edits another
// process made meanwhile survive, adopts the result as the app's config and
// returns onSaved. If the write fails, change is still applied in memory for
// this session and the returned command toasts the error instead, naming what
// couldn't be saved.
func (m *ModelManager) saveConfig(what string, change func(*config.Config), onSaved tea.Cmd) tea.Cmd {
	result := onSaved
	saved, err := config.Update(change)
	if err != nil {
		saved = m.cfg
		change(&saved)
		result = commands.ToastCmd(events.ToastError, fmt.Sprintf("couldn't save %s: %v", what, err))
	}
	m.cfg = saved
	m.main.SetConfig(saved)
	return result
}

// keybindClashes describes each custom keybind whose key the repo list already
// uses, or that another keybind took first. Such a keybind never runs, which
// the keybinds screen prevents but a hand-edited config doesn't.
func (m *ModelManager) keybindClashes() []string {
	var clashes []string
	reserved := m.main.ReservedKeys()
	claimed := map[string]string{}
	for _, bind := range m.cfg.Keybinds {
		if used, ok := keybind.FindClash(bind.Keys, reserved); ok {
			clashes = append(clashes,
				fmt.Sprintf("keybind %q won't run: %s is a gitkeeper key", bind.Name, used))
		} else if first, ok := claimed[bind.Keys]; ok {
			clashes = append(clashes,
				fmt.Sprintf("keybind %q won't run: %s is already bound to %q",
					bind.Name, bind.Keys, first))
		} else {
			claimed[bind.Keys] = bind.Name
		}
	}
	return clashes
}
