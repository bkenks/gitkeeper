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

	store := loadInteractions()
	if store["bkenks/gitkeeper"].IsZero() || store["acme/website"].IsZero() {
		t.Errorf("store = %v, want both interactions recorded", store)
	}
}
