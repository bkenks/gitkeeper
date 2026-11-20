package events

import "github.com/bkenks/gitkeeper/internal/config"

// RepoSettingsChanged saves one repo's settings.
type RepoSettingsChanged struct {
	Key  string
	Link config.RepoLink
}

func (RepoSettingsChanged) isEvent() {}

// OpenRepoSettings opens the per-repo settings screen for the given repo key.
// Tags are the repo's existing tags, for previewing its tag format; TagsErr is
// why they couldn't be read.
type OpenRepoSettings struct {
	Key     string
	Tags    []string
	TagsErr error
}

func (OpenRepoSettings) isEvent() {}
