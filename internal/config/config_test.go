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
	cfg.Repos["bkenks/gitkeeper"] = RepoLink{TagPrefix: "v", TagSuffix: "-x"}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}

	got := Load()
	if got.LoadFailed || len(got.Warnings) > 0 {
		t.Fatalf("LoadFailed=%v warnings=%q", got.LoadFailed, got.Warnings)
	}
	link, ok := got.Repos["bkenks/gitkeeper"]
	if !ok || link.TagPrefix != "v" || link.TagSuffix != "-x" {
		t.Errorf("repo link = %+v ok=%v", link, ok)
	}
}

// A config written before forges, schemes and the placeholder remote were
// removed still loads cleanly; the obsolete keys are dropped on the next save.
func TestLoadIgnoresRemovedForgeKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)
	legacy := `{
		"placeholderHost": "gitkeeper-placeholder",
		"ui": {"showForge": true},
		"behavior": {"defaultProtocol": "ftp", "confirmDelete": false},
		"forges": [{"name": "github", "host": "github.com"}],
		"repos": {
			"me/tagged": {"forge": "github", "scheme": "ssh", "tagPrefix": "v"},
			"me/plain": {"forge": "github", "scheme": "https"},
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
	if link := cfg.Repos["me/tagged"]; link.TagPrefix != "v" {
		t.Errorf("tagged link = %+v, want its tag prefix kept", link)
	}
	for _, key := range []string{"me/plain", "me/legacy"} {
		if link, ok := cfg.Repos[key]; ok {
			t.Errorf("%s = %+v, want a link with no settings dropped", key, link)
		}
	}

	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"placeholderHost", "showForge", "defaultProtocol",
		`"forges"`, `"forge"`, `"scheme"`, "upstreams", "primary"} {
		if strings.Contains(string(data), removed) {
			t.Errorf("saved config still has %s:\n%s", removed, data)
		}
	}
}
