package app

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/styles"
	"github.com/bkenks/gitkeeper/internal/ui/formtest"
)

func TestSavedColorsRestyleTheRepoList(t *testing.T) {
	t.Setenv("GITKEEPER_CONFIG", t.TempDir()+"/.gitkeeper.json")
	t.Cleanup(func() { styles.Apply(styles.DefaultPalette, true) })
	m := New(config.Default(), "test")

	edited := m.cfg
	edited.UI.Colors.Dark.Main = "#123456"
	edited.UI.Colors.Light.Main = "#654321"
	_, cmd := m.Update(events.SettingsChanged{Config: edited})

	if got := config.Load().UI.Colors; got != edited.UI.Colors {
		t.Errorf("saved colors = %+v, want %+v", got, edited.UI.Colors)
	}
	want := lipgloss.Color("#123456")
	if got := m.main.List.Styles.Title.GetBackground(); got != want {
		t.Errorf("repo list title = %v, want the new dark mode main color %v", got, want)
	}
	for _, msg := range formtest.RunCmd(cmd) {
		if state, ok := msg.(events.SetState); ok && state.State == domain.StateMain {
			return
		}
	}
	t.Error("saving settings did not return to the repo list")
}

func TestApplyColorsPicksTheTerminalMode(t *testing.T) {
	t.Cleanup(func() { styles.Apply(styles.DefaultPalette, true) })
	modes := config.ColorModes{
		Dark:  config.Colors{Accent: "#112233"},
		Light: config.Colors{Accent: "#445566", Gray: "gray"},
	}

	if err := ApplyColors(modes, true); err != nil || styles.Accent != lipgloss.Color("#112233") {
		t.Errorf("dark: accent = %v, err = %v, want #112233 and no error", styles.Accent, err)
	}
	err := ApplyColors(modes, false)
	if styles.Accent != lipgloss.Color("#445566") {
		t.Errorf("light: accent = %v, want #445566", styles.Accent)
	}
	if err == nil || !strings.Contains(err.Error(), "light mode gray color") {
		t.Errorf("light: err = %v, want one naming the light mode gray color", err)
	}
}

func TestRefreshBehindAnotherScreenKeepsTheFilter(t *testing.T) {
	isolateReposDir(t)
	m := New(configWithReposDir(t), "test")
	refresh := func() {
		_, cmd := m.Update(events.ReposRefreshed{Repos: []domain.Repo{{Name: "alpha"}, {Name: "beta"}}})
		for _, msg := range formtest.RunCmd(cmd) {
			m.Update(msg)
		}
	}
	m.Update(events.SetState{State: domain.StateMain})
	refresh()
	m.main.List.SetFilterText("alpha")

	m.Update(events.SetState{State: domain.StateSettings})
	refresh()

	if got := len(m.main.List.VisibleItems()); got != 1 {
		t.Errorf("filtered list shows %d repos after the refresh, want 1", got)
	}
}

func TestPullKeepsGoingWhileAnotherScreenIsOpen(t *testing.T) {
	t.Setenv("GITKEEPER_CONFIG", t.TempDir()+"/.gitkeeper.json")
	m := New(config.Default(), "test")
	m.Update(events.SetState{State: domain.StateSettings})

	results := make(chan events.PullResult, 1)
	results <- events.PullResult{RepoPath: "me/demo"}
	_, cmd := m.Update(events.PullAllStarted{Total: 1, Results: results})

	for _, msg := range formtest.RunCmd(cmd) {
		if _, ok := msg.(events.PullResult); ok {
			return
		}
	}
	t.Error("pull results stopped being read once another screen was active")
}
