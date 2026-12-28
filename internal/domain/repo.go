package domain

import (
	"fmt"
	"path"
	"time"
)

// Repo is one git repo under the repo directory, and an item of the repo list.
type Repo struct {
	Name, Path     string
	AbsPath        string
	LastInteracted time.Time

	// Local git state, used to gauge whether a repo can be wiped safely. These
	// are independent signals: LocalBranches counts refs/heads; UnpushedCommits
	// counts commits reachable from local branches but absent from every
	// remote-tracking ref; UncommittedFiles counts working-tree paths that
	// aren't committed at all. The last two are disjoint categories of work a
	// delete would lose.
	LocalBranches    int
	UnpushedCommits  int
	UncommittedFiles int
	// StatsFailed is set when git couldn't report the counts above, which are
	// then zero without meaning the repo is clean.
	StatsFailed bool
}

// FilterValue is what the repo list's filter matches against.
func (r Repo) FilterValue() string { return r.Name }

// Namespace is the repo's path with its own name stripped — e.g. "bkenks" for
// "bkenks/myrepo", or "foo/bar" for "foo/bar/repo". Empty for a repo sitting
// directly under the base dir.
func (r Repo) Namespace() string {
	ns := path.Dir(r.Path)
	if ns == "." {
		return ""
	}
	return ns
}

// GitStatsLabel summarizes local git state for the list row: branch count plus
// any unpushed commits or uncommitted changes — the signals for whether a repo
// still holds work that a delete would lose. Empty for repos with no branches
// (e.g. a bare or freshly-initialized repo).
func (r Repo) GitStatsLabel() string {
	if r.StatsFailed {
		return "couldn't read git state"
	}
	if r.LocalBranches == 0 {
		return ""
	}
	label := fmt.Sprintf("%d %s", r.LocalBranches, plural(r.LocalBranches, "branch", "branches"))
	if r.UnpushedCommits > 0 {
		label += fmt.Sprintf(", %d unpushed", r.UnpushedCommits)
	}
	if r.UncommittedFiles > 0 {
		label += fmt.Sprintf(", %d uncommitted %s", r.UncommittedFiles,
			plural(r.UncommittedFiles, "file", "files"))
	}
	return label
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
