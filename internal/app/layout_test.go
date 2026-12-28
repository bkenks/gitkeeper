package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/charmbracelet/x/ansi"
)

func TestScreensFitTheWindow(t *testing.T) {
	isolateReposDir(t)
	window := tea.WindowSizeMsg{Width: 80, Height: 30}
	demo := domain.Repo{Path: "me/demo"}

	for want, open := range map[domain.SessionState]tea.Msg{
		domain.StateSplash:        nil,
		domain.StateMain:          events.SetState{State: domain.StateMain},
		domain.StateConfirmDelete: events.DeleteRequested{Repo: demo},
		domain.StateCloneRepo:     events.SetState{State: domain.StateCloneRepo},
		domain.StateSettings:      events.SetState{State: domain.StateSettings},
		domain.StateRepoSettings:  events.OpenRepoSettings{Key: demo.Path},
		domain.StateKeybinds:      events.SetState{State: domain.StateKeybinds},
		domain.StateReposDir:      events.SetState{State: domain.StateMain},
	} {
		cfg := configWithReposDir(t)
		if want == domain.StateReposDir {
			cfg = config.Default()
		}
		cfg.Keybinds = []config.Keybind{{Name: "log", Keys: "ctrl+g"}, {Name: "status", Keys: "ctrl+t"}}
		m := New(cfg, "test")
		m.Update(window)
		m.Update(open)

		if m.state != want {
			t.Fatalf("%#v opened state %v, want %v", open, m.state, want)
		}
		if got := lipgloss.Height(m.View().Content); got > window.Height {
			t.Errorf("state %v renders %d rows in a %d-row window", want, got, window.Height)
		}
		if got := lipgloss.Width(m.View().Content); got > window.Width {
			t.Errorf("state %v renders %d columns in a %d-column window", want, got, window.Width)
		}
	}
}

func TestListScreensShowQuitOnce(t *testing.T) {
	isolateReposDir(t)
	window := tea.WindowSizeMsg{Width: 200, Height: 30}

	for _, state := range []domain.SessionState{
		domain.StateMain, domain.StateKeybinds,
	} {
		m := New(configWithReposDir(t), "test")
		m.Update(window)
		m.Update(events.SetState{State: state})

		if got := strings.Count(ansi.Strip(m.View().Content), "quit"); got != 1 {
			t.Errorf("state %v shows quit %d times, want 1", state, got)
		}
	}
}
