package confirm

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/charmbracelet/x/ansi"
)

func TestHelpShowsArrowsConfirmAndBack(t *testing.T) {
	previous := constants.WindowSize
	t.Cleanup(func() { constants.WindowSize = previous })
	constants.WindowSize = tea.WindowSizeMsg{Width: 120, Height: 30}

	help := ansi.Strip(New(domain.Repo{}, nil).View().Content)

	for _, want := range []string{"←/→ select", "enter confirm", "esc back"} {
		if !strings.Contains(help, want) {
			t.Errorf("view lacks %q:\n%s", want, help)
		}
	}
}

func TestArrowsMoveBetweenYesAndNo(t *testing.T) {
	m := New(domain.Repo{}, nil)

	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.cursor != choiceYes {
		t.Fatalf("← left the cursor on %v, want yes", m.cursor)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.cursor != choiceNo {
		t.Errorf("→ left the cursor on %v, want no", m.cursor)
	}
}
