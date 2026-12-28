package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfigFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadFallsBackToDefaultsForUnparseableConfig(t *testing.T) {
	writeConfigFile(t, `{"keybinds": [`)

	cfg := Load()
	if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], "using defaults") {
		t.Errorf("Warnings = %q, want one explaining the failure", cfg.Warnings)
	}
	if cfg.UI != Default().UI {
		t.Errorf("UI = %+v, want the defaults", cfg.UI)
	}
}

func TestUpdateRefusesToOverwriteUnparseableConfig(t *testing.T) {
	const broken = `{"keybinds": [`
	path := writeConfigFile(t, broken)

	_, err := Update(func(c *Config) { c.Tools.Shell = "zsh" })
	if err == nil {
		t.Fatal("Update succeeded over a config that doesn't parse")
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != broken {
		t.Errorf("file was rewritten to %q", data)
	}
}

func TestUpdateKeepsEditsMadeByAnotherWriter(t *testing.T) {
	writeConfigFile(t, `{}`)
	stale := Load()

	if _, err := Update(func(c *Config) {
		c.ReposDir = "/written/elsewhere"
	}); err != nil {
		t.Fatal(err)
	}

	got, err := Update(func(c *Config) { c.Tools.Shell = "zsh" })
	if err != nil {
		t.Fatal(err)
	}
	if got.ReposDir != "/written/elsewhere" {
		t.Errorf("ReposDir = %q, want the other writer's edit kept", got.ReposDir)
	}
	if stale.Tools.Shell == "zsh" {
		t.Error("Update mutated a previously loaded config")
	}
}

func TestUpdateCreatesMissingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", ".gitkeeper.json")
	t.Setenv("GITKEEPER_CONFIG", path)

	if _, err := Update(func(c *Config) { c.Tools.Shell = "zsh" }); err != nil {
		t.Fatal(err)
	}
	if Load().Tools.Shell != "zsh" {
		t.Error("change not persisted")
	}
}

func TestLoadNormalizesReposDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeConfigFile(t, `{"reposDir": "~/repos/../gitkeeper/"}`)

	if got, want := Load().ReposDir, filepath.Join(home, "gitkeeper"); got != want {
		t.Errorf("ReposDir = %q, want %q", got, want)
	}
}
