package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCanonicalizesHandEditedKeybinds(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)

	edited := `{"keybinds":[{"name":"log","keys":"Ctrl + G","command":"git log"},` +
		`{"name":"broken","keys":"ctrl + banana","command":"true"}]}`
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := Load()
	if got := cfg.Keybinds[0].Keys; got != "ctrl+g" {
		t.Errorf("Keys = %q, want ctrl+g", got)
	}
	if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], "broken") {
		t.Errorf("Warnings = %q, want one naming the unparseable keybind", cfg.Warnings)
	}
	if cfg.LoadFailed {
		t.Error("a bad keybind must not mark the whole config as failed to load")
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GITKEEPER_CONFIG", filepath.Join(dir, ".gitkeeper.json"))

	cfg := Default()
	cfg.Behavior.ConfirmDelete = false
	cfg.Keybinds = []Keybind{{Name: "log", Keys: "ctrl+g", Command: "git log"}}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}

	got := Load()
	if got.LoadFailed || len(got.Warnings) > 0 {
		t.Fatalf("LoadFailed=%v warnings=%q", got.LoadFailed, got.Warnings)
	}
	if got.Behavior.ConfirmDelete {
		t.Error("confirmDelete not saved")
	}
	if len(got.Keybinds) != 1 || got.Keybinds[0].Name != "log" {
		t.Errorf("keybinds = %+v", got.Keybinds)
	}
}

// A config written before forges, schemes, the placeholder remote, release
// tags and per-repo settings were removed still loads cleanly; the obsolete
// keys are dropped on the next save.
func TestLoadIgnoresRemovedKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)
	legacy := `{
		"placeholderHost": "gitkeeper-placeholder",
		"ui": {"showForge": true},
		"behavior": {"defaultProtocol": "ftp", "confirmDelete": false},
		"forges": [{"name": "github", "host": "github.com"}],
		"repos": {
			"me/tagged": {"forge": "github", "scheme": "ssh", "tagPrefix": "v", "tagSuffix": "-x"},
			"me/legacy": {"upstreams": ["github"], "origin": "github", "forges": ["github"], "primary": "github"}
		}
	}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := Load()
	if cfg.LoadFailed || len(cfg.Warnings) > 0 {
		t.Fatalf("LoadFailed=%v warnings=%q", cfg.LoadFailed, cfg.Warnings)
	}
	if cfg.Behavior.ConfirmDelete {
		t.Error("confirmDelete not read alongside the removed keys")
	}

	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"placeholderHost", "showForge", "defaultProtocol",
		`"forges"`, `"repos"`, "tagPrefix"} {
		if strings.Contains(string(data), removed) {
			t.Errorf("saved config still has %s:\n%s", removed, data)
		}
	}
}
