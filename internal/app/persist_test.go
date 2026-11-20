package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/events"
)

// newPersistedApp writes cfg to a temp config file and starts the app on it.
func newPersistedApp(t *testing.T, cfg config.Config) *ModelManager {
	t.Helper()
	t.Setenv("GITKEEPER_CONFIG", filepath.Join(t.TempDir(), ".gitkeeper.json"))
	cfg.ReposDir = t.TempDir()
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	return New(config.Load(), "test")
}

func linkedRepoConfig() config.Config {
	cfg := config.Default()
	cfg.Forges = []config.Forge{{Name: "github", Host: "github.com"}}
	cfg.Repos["me/demo"] = config.RepoLink{Forge: "github"}
	return cfg
}

func TestAppSaveKeepsEditWrittenByAnotherProcess(t *testing.T) {
	m := newPersistedApp(t, linkedRepoConfig())

	if _, err := config.Update(func(c *config.Config) {
		c.Tools.Shell = "set elsewhere"
	}); err != nil {
		t.Fatal(err)
	}
	keybinds := []config.Keybind{{Name: "log", Keys: "ctrl+g", Command: "git log"}}
	m.Update(events.KeybindsChanged{Keybinds: keybinds})

	if got := config.Load().Tools.Shell; got != "set elsewhere" {
		t.Errorf("Tools.Shell = %q, want the other process's write to survive", got)
	}
}

func TestEmptyRepoSettingsRemoveTheRepoLink(t *testing.T) {
	m := newPersistedApp(t, linkedRepoConfig())

	m.Update(events.RepoSettingsChanged{Key: "me/demo", Link: config.RepoLink{}})

	if link, ok := config.Load().Repos["me/demo"]; ok {
		t.Errorf("link = %+v, want the empty link removed", link)
	}
}

func TestRepoDeletedRemovesTheDeletedRepoLink(t *testing.T) {
	cfg := linkedRepoConfig()
	cfg.Repos["me/other"] = config.RepoLink{Forge: "github"}
	m := newPersistedApp(t, cfg)

	m.Update(events.RepoDeleted{Key: "me/other"})

	repos := config.Load().Repos
	if _, ok := repos["me/other"]; ok {
		t.Error("deleted repo's link still saved")
	}
	if _, ok := repos["me/demo"]; !ok {
		t.Error("an unrelated repo link was removed")
	}
}

func TestSettingsSaveDoesNotOverwriteUnparseableConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)
	const broken = `{"forges": [`
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(config.Load(), "test")

	edited := m.cfg.Clone()
	edited.Behavior.ConfirmDelete = false
	m.Update(events.SettingsChanged{Config: edited})

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != broken {
		t.Errorf("config overwritten with %q", data)
	}
	if m.cfg.Behavior.ConfirmDelete {
		t.Error("setting should still apply for the session")
	}
}

func TestInitWarnsAboutClashingKeybinds(t *testing.T) {
	cfg := linkedRepoConfig()
	cfg.Keybinds = []config.Keybind{
		{Name: "shadow", Keys: "c", Command: "true"},
		{Name: "first", Keys: "ctrl+g", Command: "true"},
		{Name: "second", Keys: "ctrl+g", Command: "true"},
	}
	m := newPersistedApp(t, cfg)

	clashes := m.keybindClashes()
	if len(clashes) != 2 ||
		!strings.Contains(clashes[0], "shadow") || !strings.Contains(clashes[1], "second") {
		t.Errorf("clashes = %q", clashes)
	}
}
