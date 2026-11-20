package reposettings

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/ui/formtest"
)

func press(m *Model, msg tea.Msg) []tea.Msg {
	return formtest.Press(m, msg, func(msg tea.Msg) bool {
		_, ok := msg.(events.SetState)
		return ok
	})
}

func newTestModel() *Model {
	m := New("me/demo")
	press(m, m.Init())
	return m
}

func TestShowsUnderConstruction(t *testing.T) {
	m := newTestModel()

	if view := m.View().Content; !strings.Contains(view, "Under construction") {
		t.Errorf("view = %q, want the under-construction note", view)
	}
}

func TestKeysGoBackToTheRepoList(t *testing.T) {
	keys := map[string]tea.KeyPressMsg{
		"esc":    {Code: tea.KeyEscape},
		"enter":  {Code: tea.KeyEnter},
		"ctrl+s": {Code: 's', Mod: tea.ModCtrl},
	}
	for name, k := range keys {
		t.Run(name, func(t *testing.T) {
			m := newTestModel()

			emitted := press(m, k)

			if len(emitted) != 1 {
				t.Fatalf("emitted %v, want one SetState", emitted)
			}
			if state, ok := emitted[0].(events.SetState); !ok || state.State != domain.StateMain {
				t.Errorf("emitted %v, want SetState to the repo list", emitted[0])
			}
		})
	}
}
