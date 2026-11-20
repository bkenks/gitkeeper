package reposdir

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/ui/formtest"
	"github.com/charmbracelet/x/ansi"
)

var saveKey = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

// press sends msg and returns what the screen emits for the app:
// ReposDirChosen, or quitting.
func press(m *Model, msg tea.Msg) []tea.Msg {
	return formtest.Press(m, msg, func(msg tea.Msg) bool {
		switch msg.(type) {
		case events.ReposDirChosen, tea.QuitMsg:
			return true
		}
		return false
	})
}

func newTestModel(t *testing.T, reposDir string) *Model {
	t.Helper()
	t.Setenv(config.ReposEnvVar, "")
	cfg := config.Default()
	cfg.ReposDir = reposDir
	m := New(cfg, errors.New("no repo directory"))
	press(m, m.Init())
	return m
}

func TestSaveKeyChoosesTheTypedDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repos")
	m := newTestModel(t, dir)

	emitted := press(m, saveKey)

	if len(emitted) != 1 {
		t.Fatalf("emitted %v, want one ReposDirChosen", emitted)
	}
	if chosen, ok := emitted[0].(events.ReposDirChosen); !ok || chosen.Dir != dir {
		t.Errorf("emitted %v, want ReposDirChosen{%q}", emitted[0], dir)
	}
}

func TestSaveKeyNeedsAValidDir(t *testing.T) {
	m := newTestModel(t, "")

	if emitted := press(m, saveKey); len(emitted) != 0 {
		t.Fatalf("emitted %v with no directory, want nothing", emitted)
	}
	formtest.Type(m, "relative/path")
	if emitted := press(m, saveKey); len(emitted) != 0 {
		t.Fatalf("emitted %v for a relative directory, want nothing", emitted)
	}
	if m.form.GetFocusedField().Error() == nil {
		t.Error("the field shows no error after a refused save")
	}
}

func TestEscDoesNotLeave(t *testing.T) {
	m := newTestModel(t, "")

	if emitted := press(m, tea.KeyPressMsg{Code: tea.KeyEscape}); len(emitted) != 0 {
		t.Errorf("esc emitted %v, want nothing: there is no screen to go back to", emitted)
	}
	emitted := press(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if len(emitted) != 1 {
		t.Fatalf("ctrl+c emitted %v, want quit", emitted)
	}
}

func TestHelpShowsSaveAndQuit(t *testing.T) {
	m := newTestModel(t, "")

	help := ansi.Strip(m.View().Content)

	for _, want := range []string{"ctrl+s save", "ctrl+c quit"} {
		if !strings.Contains(help, want) {
			t.Errorf("view lacks %q:\n%s", want, help)
		}
	}
}
