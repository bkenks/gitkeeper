package repomgr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bkenks/gitkeeper/internal/atomicfile"
	"github.com/bkenks/gitkeeper/internal/config"
)

type interactionStore map[string]time.Time

// interactionsFilePath sits in config.DataDir, so the dev build keeps its own
// recency history.
func interactionsFilePath() string {
	return filepath.Join(config.DataDir(), "interactions.json")
}

var errDamagedHistory = errors.New("recent-use history was damaged")

// loadInteractions reads the recency history, which is empty until a repo is
// first opened. If the file doesn't parse it returns errDamagedHistory along
// with whatever entries it could read.
func loadInteractions() (interactionStore, error) {
	store := make(interactionStore)
	data, err := os.ReadFile(interactionsFilePath())
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return store, err
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return store, errDamagedHistory
	}
	if store == nil { // the file holds a JSON null
		store = make(interactionStore)
	}
	return store, nil
}

// SaveInteraction records the timestamp this repo was last opened. An error
// only costs the repo its place in the recency sort, so callers report it
// without stopping the action that triggered it. A damaged history file is set
// aside rather than overwritten, which is also reported as an error.
func SaveInteraction(repoPath string) error {
	path := interactionsFilePath()
	store, loadErr := loadInteractions()
	if errors.Is(loadErr, errDamagedHistory) {
		backup := path + ".bad"
		if err := os.Rename(path, backup); err != nil {
			return fmt.Errorf("couldn't record recent use: %w", err)
		}
		loadErr = fmt.Errorf("%w; old file kept as %s", loadErr, filepath.Base(backup))
	} else if loadErr != nil {
		return fmt.Errorf("couldn't record recent use: %w", loadErr)
	}

	store[repoPath] = time.Now()
	data, err := json.Marshal(store)
	if err == nil {
		err = atomicfile.Write(path, data)
	}
	if err != nil {
		return fmt.Errorf("couldn't record recent use: %w", err)
	}
	return loadErr
}
