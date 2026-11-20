package events

// OpenRepoSettings opens the per-repo settings screen for the given repo key.
type OpenRepoSettings struct {
	Key string
}

func (OpenRepoSettings) isEvent() {}
