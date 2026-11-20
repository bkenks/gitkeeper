package reposettings

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/ui/formtest"
)

var (
	enterKey = tea.KeyPressMsg{Code: tea.KeyEnter}
	rightKey = tea.KeyPressMsg{Code: tea.KeyRight}
	escKey   = tea.KeyPressMsg{Code: tea.KeyEscape}
)

func press(m *Model, msg tea.Msg) []tea.Msg {
	return formtest.Press(m, msg, func(msg tea.Msg) bool {
		switch msg.(type) {
		case events.RepoSettingsChanged, events.SetState:
			return true
		}
		return false
	})
}

func linkedConfig() config.Config {
	cfg := config.Default()
	cfg.Forges = []config.Forge{
		{Name: "github", Host: "github.com"},
		{Name: "forgejo", Host: "fj.example.com"},
	}
	cfg.Repos["me/demo"] = config.RepoLink{
		Forge: "github", Scheme: config.SchemeSSH,
	}
	return cfg
}

func newTestModel(cfg config.Config) *Model {
	m := New(cfg, "me/demo")
	press(m, m.Init())
	return m
}

// submit presses enter until the form emits, returning the saved link.
func submit(t *testing.T, m *Model) config.RepoLink {
	t.Helper()
	for range 10 {
		for _, msg := range press(m, enterKey) {
			if changed, ok := msg.(events.RepoSettingsChanged); ok {
				return changed.Link
			}
		}
	}
	t.Fatal("form never submitted")
	return config.RepoLink{}
}

func TestSubmitKeepsForgeLinks(t *testing.T) {
	m := newTestModel(linkedConfig())

	link := submit(t, m)

	if link.Forge != "github" || link.Scheme != config.SchemeSSH {
		t.Errorf("forge links = %+v, want them unchanged", link)
	}
}

func TestChangingForgeRelinksRepo(t *testing.T) {
	m := newTestModel(linkedConfig())
	press(m, rightKey)

	if link := submit(t, m); link.Forge != "forgejo" {
		t.Errorf("link = %+v, want forgejo as the forge", link)
	}
}

func TestForgeMissingFromRegistryStaysSelected(t *testing.T) {
	cfg := linkedConfig()
	cfg.Repos["me/demo"] = config.RepoLink{Forge: "gone"}
	m := newTestModel(cfg)

	if link := submit(t, m); link.Forge != "gone" {
		t.Errorf("link = %+v, want the unregistered forge kept", link)
	}
}

func TestEmptyRegistryStillSubmits(t *testing.T) {
	m := newTestModel(config.Default())

	if link := submit(t, m); link.Forge != "" {
		t.Errorf("link = %+v, want no forge", link)
	}
}

func TestEscLeavesWithoutSaving(t *testing.T) {
	m := newTestModel(linkedConfig())
	press(m, rightKey)

	emitted := press(m, escKey)

	if len(emitted) != 1 {
		t.Fatalf("emitted %v, want one SetState", emitted)
	}
	if state, ok := emitted[0].(events.SetState); !ok || state.State != domain.StateMain {
		t.Errorf("emitted %v, want SetState to the repo list", emitted[0])
	}
}

func TestSaveKeySavesFromAnyField(t *testing.T) {
	m := newTestModel(linkedConfig())
	press(m, rightKey)

	emitted := press(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})

	if len(emitted) == 0 {
		t.Fatal("ctrl+s did not save")
	}
	changed, ok := emitted[0].(events.RepoSettingsChanged)
	if !ok || changed.Link.Forge != "forgejo" {
		t.Errorf("emitted %v, want RepoSettingsChanged with forge forgejo", emitted)
	}
}
