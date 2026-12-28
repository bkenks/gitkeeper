package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/keybind"
	"github.com/bkenks/gitkeeper/internal/repomgr"
	"github.com/bkenks/gitkeeper/internal/styles"
	"github.com/bkenks/gitkeeper/internal/ui/clonerepos"
	"github.com/bkenks/gitkeeper/internal/ui/confirm"
	"github.com/bkenks/gitkeeper/internal/ui/keybinds"
	"github.com/bkenks/gitkeeper/internal/ui/repolist"
	"github.com/bkenks/gitkeeper/internal/ui/reposettings"
	"github.com/bkenks/gitkeeper/internal/ui/settings"
	"github.com/bkenks/gitkeeper/internal/ui/splash"
)

const (
	toastHold     = 4 * time.Second       // full-opacity dwell before fading out
	toastFrame    = 45 * time.Millisecond // fade animation frame interval
	toastFadeStep = 0.18                  // opacity delta per fade frame
)

type toastPhase int

const (
	toastFadeIn toastPhase = iota
	toastHolding
	toastFadeOut
)

type ModelManager struct {
	cfg config.Config

	// main outlives the other screens, which are built each time they open.
	main   repolist.Model
	state  domain.SessionState
	active tea.Model

	// clone batch progress
	cloneTotal    int
	cloneDone     int
	cloneFail     int
	cloneProgress progress.Model

	toast        string
	toastLevel   events.ToastLevel
	toastSeq     int
	toastOpacity float64
	toastPhase   toastPhase
}

func New(cfg config.Config, version string) *ModelManager {
	commands.SetDeps(cfg)

	// Restore the persisted view settings before building the repo list.
	domain.ShowStats = cfg.UI.ShowStats
	domain.ShowFullPath = cfg.UI.ShowFullPath
	domain.Sort = domain.ParseSortMode(cfg.UI.SortMode)

	m := &ModelManager{
		cfg:           cfg,
		main:          *repolist.New(),
		state:         domain.StateSplash,
		active:        splash.New(version),
		cloneProgress: styles.NewProgress(),
	}

	m.main.SetKeybinds(cfg.Keybinds)
	return m
}

func (m *ModelManager) Init() tea.Cmd {
	cmds := []tea.Cmd{m.active.Init()}
	if m.cfg.ValidateRepoRoot() == nil {
		cmds = append(cmds, commands.RefreshReposCmd())
	}
	warnings := append(slices.Clone(m.cfg.Warnings), m.keybindClashes()...)
	if len(warnings) > 0 {
		cmds = append(cmds, m.toastCmd(events.ToastError, strings.Join(warnings, "; ")))
	}
	return tea.Batch(cmds...)
}

func (m *ModelManager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		constants.WindowSize = msg

	case events.Event:
		switch msg := msg.(type) {

		case events.SetState:
			switch msg.State {
			case domain.StateMain:
				cmds = append(cmds, m.showMainOrReposDir())
			case domain.StateCloneRepo:
				cmds = append(cmds, m.show(msg.State, clonerepos.New()))
			case domain.StateSettings:
				cmds = append(cmds, m.show(msg.State, settings.New(m.cfg)))
			case domain.StateKeybinds:
				cmds = append(cmds, m.show(msg.State, keybinds.New(m.cfg, m.main.ReservedKeys())))
			}

		case events.DeleteRequested:
			if m.cfg.Behavior.ConfirmDelete {
				cmds = append(cmds, m.show(domain.StateConfirmDelete, confirm.New(msg.Repo)))
			} else {
				cmds = append(cmds, commands.DeleteRepoCmd(msg.Repo.Path, msg.Repo.AbsPath))
			}

		case events.StartRepoClone:
			// Parse each pasted URL and clone it as given.
			var clones []repomgr.Clone
			var bad int
			seen := map[string]bool{}
			for _, raw := range msg.RepoUrls {
				if strings.TrimSpace(raw) == "" {
					continue
				}
				clone, err := repomgr.NewClone(raw)
				if err != nil {
					bad++
					continue
				}
				if seen[clone.Key] {
					continue // the same repo pasted twice would clone into one directory
				}
				seen[clone.Key] = true
				clones = append(clones, clone)
			}
			if bad > 0 {
				cmds = append(cmds, m.toastCmd(events.ToastError, fmt.Sprintf("%d url(s) couldn't be parsed", bad)))
			}
			cmds = append(cmds, commands.SetState(domain.StateMain))
			m.cloneTotal = len(clones)
			m.cloneDone = 0
			m.cloneFail = 0
			if len(clones) > 0 {
				cmds = append(cmds, commands.CloneReposExecCmd(clones))
			}

		case events.CloneRepoExec:
			if msg.Err != nil {
				m.cloneFail++
			}
			if m.cloneDone < m.cloneTotal {
				m.cloneDone++
			}
			if m.cloneDone == m.cloneTotal {
				summary := fmt.Sprintf("cloned %d/%d", m.cloneTotal-m.cloneFail, m.cloneTotal)
				cmds = append(cmds,
					commands.RefreshReposCmd(),
					m.toastCmd(events.ToastInfo, summary),
				)
			}

		case events.KeybindsChanged:
			cmds = append(cmds, m.saveKeybinds(msg.Keybinds))

		case events.RunKeybind:
			cmds = append(cmds, commands.RunKeybindCmd(msg.Keybind, msg.Dir))

		case events.OpenRepoSettings:
			cmds = append(cmds, m.show(domain.StateRepoSettings, reposettings.New(msg.Key)))

		case events.RepoDeleted:
			if msg.Err != nil {
				cmds = append(cmds, m.toastCmd(events.ToastError, fmt.Sprintf("delete failed: %v", msg.Err)))
			} else {
				cmds = append(cmds, m.toastCmd(events.ToastInfo, "repo deleted"))
			}
			cmds = append(cmds, commands.RefreshReposCmd())

		case events.PullAllReposComplete:
			cmds = append(cmds,
				commands.RefreshReposCmd(),
				m.toastCmd(events.ToastInfo, msg.Summary()),
			)

		case events.ReposRefreshed:
			cmds = append(cmds, m.main.UpdateRepoList(msg.RepoList))

		case events.SortModeChanged:
			setMode := func(c *config.Config) { c.UI.SortMode = string(msg.Mode) }
			if cmd := m.saveConfig("sort order", setMode); cmd != nil {
				cmds = append(cmds, cmd)
			} else {
				cmds = append(cmds, m.toastCmd(events.ToastInfo, "sorted by "+msg.Mode.Label()))
			}

		case events.CmdComplete:
			if msg.Err != nil {
				cmds = append(cmds, m.toastCmd(events.ToastError, fmt.Sprintf("command failed: %v", msg.Err)))
			}
			cmds = append(cmds, commands.RefreshReposCmd())

		case events.Toast:
			m.toast = msg.Msg
			m.toastLevel = msg.Level
			m.toastSeq++
			m.toastOpacity = 0
			m.toastPhase = toastFadeIn
			cmds = append(cmds, toastTick(m.toastSeq))

		case events.ToastAnim:
			if msg.Seq != m.toastSeq {
				break // stale animation from a superseded toast
			}
			switch m.toastPhase {
			case toastFadeIn:
				if m.toastOpacity += toastFadeStep; m.toastOpacity >= 1 {
					m.toastOpacity = 1
					m.toastPhase = toastHolding
					cmds = append(cmds, tea.Tick(toastHold, toastAnimMsg(msg.Seq)))
				} else {
					cmds = append(cmds, toastTick(msg.Seq))
				}
			case toastHolding:
				m.toastPhase = toastFadeOut
				cmds = append(cmds, toastTick(msg.Seq))
			case toastFadeOut:
				if m.toastOpacity -= toastFadeStep; m.toastOpacity <= 0 {
					m.toastOpacity = 0
					m.toast = ""
				} else {
					cmds = append(cmds, toastTick(msg.Seq))
				}
			}
		case events.SettingsChanged:
			cmds = append(cmds, m.applySettings(msg.Config))
		case events.ReposDirChosen:
			cmds = append(cmds, m.applyReposDir(msg.Dir))
		}
	}

	var cmd tea.Cmd
	if m.active != tea.Model(&m.main) && !isInput(msg) {
		_, cmd = m.main.Update(msg)
		cmds = append(cmds, cmd)
	}
	m.active, cmd = m.active.Update(msg)
	return m, tea.Batch(append(cmds, cmd)...)
}

// show makes screen the active one.
func (m *ModelManager) show(state domain.SessionState, screen tea.Model) tea.Cmd {
	m.state, m.active = state, screen
	return screen.Init()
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

func (m *ModelManager) View() tea.View {
	active := m.active.View()
	body := active.Content
	// The clone screen renders full-bleed; everything else keeps DocStyle's
	// generous vertical margins.
	doc := styles.DocStyle
	if m.state == domain.StateCloneRepo {
		doc = styles.FullDocStyle
	}
	body = doc.Render(body)
	// The footer region is a single reserved line (FooterReservedLines). A clone
	// batch in flight owns it — showing a live gradient bar between the per-repo
	// terminal handovers — otherwise it's the toast line.
	footer := m.renderToast()
	if line := m.renderCloneProgress(); line != "" {
		footer = line
	}
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, body, footer))
	v.AltScreen = true
	if cursor := active.Cursor; cursor != nil {
		v.Cursor = cursor
		v.Cursor.X += doc.GetMarginLeft()
		v.Cursor.Y += doc.GetMarginTop()
	}
	return v
}

func (m *ModelManager) saveKeybinds(keybinds []config.Keybind) tea.Cmd {
	m.main.SetKeybinds(keybinds)
	setKeybinds := func(c *config.Config) { c.Keybinds = keybinds }
	if cmd := m.saveConfig("keybinds", setKeybinds); cmd != nil {
		return cmd
	}
	return m.toastCmd(events.ToastInfo, "keybinds saved")
}

// saveConfig applies change to the config file, re-read first so edits another
// process made meanwhile survive, and adopts the result as the app's config. If
// the write fails, change is still applied in memory for this session and the
// returned command toasts the error, naming what couldn't be saved. It returns
// nil on success.
func (m *ModelManager) saveConfig(what string, change func(*config.Config)) tea.Cmd {
	saved, err := config.Update(change)
	if err != nil {
		change(&m.cfg)
		commands.SetDeps(m.cfg)
		return m.toastCmd(events.ToastError, fmt.Sprintf("couldn't save %s: %v", what, err))
	}
	m.cfg = saved
	commands.SetDeps(m.cfg)
	return nil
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

// renderCloneProgress draws a gradient bar while a clone batch is in flight.
// Empty once every repo is done, so the final summary toast can take the footer.
func (m *ModelManager) renderCloneProgress() string {
	if m.cloneTotal == 0 || m.cloneDone >= m.cloneTotal {
		return ""
	}
	m.cloneProgress.SetWidth(styles.ProgressBarWidth(constants.WindowSize.Width))
	pct := float64(m.cloneDone) / float64(m.cloneTotal)
	label := styles.Subtle(fmt.Sprintf(" cloning %d/%d", m.cloneDone+1, m.cloneTotal))
	return "  " + m.cloneProgress.ViewAs(pct) + label
}

func (m *ModelManager) renderToast() string {
	width := constants.WindowSize.Width
	if m.toast == "" {
		return styles.ToastIdleStyle.Width(width).Render("")
	}
	return styles.RenderToast(m.toast, m.toastLevel == events.ToastError, m.toastOpacity, width)
}

func (m *ModelManager) toastCmd(level events.ToastLevel, msg string) tea.Cmd {
	return func() tea.Msg {
		return events.Toast{Msg: msg, Level: level}
	}
}

// toastAnimMsg returns a tea.Tick callback that emits a ToastAnim for seq.
func toastAnimMsg(seq int) func(time.Time) tea.Msg {
	return func(time.Time) tea.Msg { return events.ToastAnim{Seq: seq} }
}

// toastTick schedules the next fade frame for seq.
func toastTick(seq int) tea.Cmd { return tea.Tick(toastFrame, toastAnimMsg(seq)) }
