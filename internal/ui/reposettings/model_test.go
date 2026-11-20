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
	cfg.Repos["me/demo"] = config.RepoLink{TagPrefix: "old/v"}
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

func TestSubmitSavesTrimmedTagFormat(t *testing.T) {
	m := newTestModel(config.Default(), nil)
	formtest.Type(m, " mypkg/v ")
	press(m, enterKey)
	formtest.Type(m, "-x")

	link := submit(t, m)

	if link.TagPrefix != "mypkg/v" || link.TagSuffix != "-x" {
		t.Errorf("tag format = %q/%q, want trimmed mypkg/v and -x", link.TagPrefix, link.TagSuffix)
	}
}

func TestSubmitKeepsStoredTagFormat(t *testing.T) {
	m := newTestModel(linkedConfig(), nil)

	if link := submit(t, m); link.TagPrefix != "old/v" {
		t.Errorf("link = %+v, want the stored prefix kept", link)
	}
}

func TestInvalidPrefixBlocksSubmit(t *testing.T) {
	m := newTestModel(config.Default(), nil)
	formtest.Type(m, "my pkg/")

	for range 10 {
		for _, msg := range press(m, enterKey) {
			if _, ok := msg.(events.RepoSettingsChanged); ok {
				t.Fatal("saved a prefix git can't use in a tag")
			}
		}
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
	m := newTestModel(config.Default(), nil)
	formtest.Type(m, "v")

	emitted := press(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})

	if len(emitted) == 0 {
		t.Fatal("ctrl+s did not save")
	}
	changed, ok := emitted[0].(events.RepoSettingsChanged)
	if !ok || changed.Link.TagPrefix != "v" {
		t.Errorf("emitted %v, want RepoSettingsChanged with prefix v", emitted)
	}
}
