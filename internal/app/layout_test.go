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

func TestKeybindFormsFitTheWindow(t *testing.T) {
	isolateReposDir(t)
	saveKey := tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	forms := map[string][]tea.Msg{
		"new":             {tea.KeyPressMsg{Code: 'n', Text: "n"}},
		"new with errors": {tea.KeyPressMsg{Code: 'n', Text: "n"}, saveKey},
		"edit":            {tea.KeyPressMsg{Code: 'e', Text: "e"}},
		"delete":          {tea.KeyPressMsg{Code: '\\', Mod: tea.ModCtrl}},
	}
	sizes := []tea.WindowSizeMsg{{Width: 60, Height: 24}, {Width: 80, Height: 24}, {Width: 80, Height: 30}}

	for name, keys := range forms {
		for _, window := range sizes {
			for _, resized := range []bool{false, true} {
				cfg := configWithReposDir(t)
				cfg.Keybinds = []config.Keybind{{Name: "log", Keys: "ctrl+g", Command: "git log"}}
				m := New(cfg, "test")
				opened := window
				if resized {
					opened = tea.WindowSizeMsg{Width: 120, Height: 50}
				}
				m.Update(opened)
				m.Update(events.SetState{State: domain.StateKeybinds})
				for _, key := range keys {
					m.Update(key)
				}
				if resized {
					m.Update(window)
				}

				width, height := lipgloss.Size(m.View().Content)
				if width > window.Width || height > window.Height {
					t.Errorf("%s form (resized: %v) renders %dx%d in a %dx%d window",
						name, resized, width, height, window.Width, window.Height)
				}
			}
		}
	}
}

func TestSettingsFitTheWindowWithErrors(t *testing.T) {
	isolateReposDir(t)
	window := tea.WindowSizeMsg{Width: 80, Height: 24}
	cfg := configWithReposDir(t)
	bad := config.Colors{Main: "red", Accent: "green", Gray: "blue"}
	cfg.UI.Colors = config.ColorModes{Dark: bad, Light: bad}
	m := New(cfg, "test")
	m.Update(window)
	m.Update(events.SetState{State: domain.StateSettings})
	m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})

	content := m.View().Content
	if !strings.Contains(ansi.Strip(content), "hex color") {
		t.Fatalf("saving bad colors shows no error:\n%s", ansi.Strip(content))
	}
	if got := lipgloss.Height(content); got > window.Height {
		t.Errorf("settings render %d rows in a %d-row window", got, window.Height)
	}
}

func TestFormsRewrapWhenTheWindowGrows(t *testing.T) {
	isolateReposDir(t)
	wide := tea.WindowSizeMsg{Width: 120, Height: 50}
	render := func(sizes ...tea.WindowSizeMsg) string {
		m := New(configWithReposDir(t), "test")
		m.Update(sizes[0])
		m.Update(events.SetState{State: domain.StateSettings})
		for _, size := range sizes {
			m.Update(size)
		}
		return ansi.Strip(m.View().Content)
	}
	if got, want := render(tea.WindowSizeMsg{Width: 60, Height: 50}, wide), render(wide); got != want {
		t.Errorf("settings after growing the window:\n%s\nwant:\n%s", got, want)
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
