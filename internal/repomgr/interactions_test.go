package repomgr

import (
	"os"
	"testing"

	"github.com/bkenks/gitkeeper/internal/config"
)

func TestSaveInteractionWritesUnderTheBuildsDirName(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	if err := SaveInteraction("bkenks/gitkeeper"); err != nil {
		t.Fatalf("SaveInteraction: %v", err)
	}
	if err := SaveInteraction("acme/website"); err != nil {
		t.Fatalf("SaveInteraction: %v", err)
	}

	dir := config.DataDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	if len(entries) != 1 || entries[0].Name() != "interactions.json" {
		t.Errorf("%s holds %v, want only interactions.json with no temp files left", dir, entries)
	}

	store, err := loadInteractions()
	if err != nil {
		t.Fatal(err)
	}
	if store["bkenks/gitkeeper"].IsZero() || store["acme/website"].IsZero() {
		t.Errorf("store = %v, want both interactions recorded", store)
	}
}

func writeInteractions(t *testing.T, content string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := os.MkdirAll(config.DataDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(interactionsFilePath(), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSaveInteractionSetsADamagedHistoryAside(t *testing.T) {
	const damaged = `{"acme/website": "2026-01-02T03:04:05Z", "bkenks/`
	writeInteractions(t, damaged)

	if err := SaveInteraction("me/demo"); err == nil {
		t.Error("SaveInteraction said nothing about the damaged history")
	}
	kept, err := os.ReadFile(interactionsFilePath() + ".bad")
	if err != nil || string(kept) != damaged {
		t.Errorf("kept %q, %v; want the damaged file as it was", kept, err)
	}

	if err := SaveInteraction("me/other"); err != nil {
		t.Errorf("SaveInteraction still fails once the damage is set aside: %v", err)
	}
	store, err := loadInteractions()
	if err != nil {
		t.Fatal(err)
	}
	if store["me/demo"].IsZero() || store["me/other"].IsZero() {
		t.Errorf("store = %v, want both new interactions recorded", store)
	}
}

func TestSaveInteractionAcceptsANullHistory(t *testing.T) {
	writeInteractions(t, "null")
	if err := SaveInteraction("me/demo"); err != nil {
		t.Errorf("SaveInteraction = %v", err)
	}
}
