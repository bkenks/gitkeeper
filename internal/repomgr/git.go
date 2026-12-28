package repomgr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bkenks/gitkeeper/internal/config"
	"github.com/bkenks/gitkeeper/internal/domain"
)

// RepoDir returns the on-disk path for a repo key under baseDir.
func RepoDir(baseDir, key string) string {
	return filepath.Join(baseDir, filepath.FromSlash(key))
}

// List walks baseDir and returns every git repo found, annotated with its
// local git stats. A repo is any directory containing a .git entry; walking
// stops descending once one is found, so nested namespaces work.
func List(cfg config.Config) ([]domain.Repo, error) {
	if err := cfg.ValidateRepoRoot(); err != nil {
		return nil, err
	}
	base := cfg.RepoRoot()
	// WalkDir doesn't follow a symlinked root, so walk its target and report
	// paths under base as configured.
	root, err := filepath.EvalSymlinks(base)
	if err != nil {
		return nil, fmt.Errorf("resolving %s: %w", base, err)
	}
	// Without a readable history the recency sort is just less useful, and
	// SaveInteraction reports the problem the next time a repo is opened.
	interactions, _ := loadInteractions()

	var repos []domain.Repo
	err = filepath.WalkDir(root, func(walked string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable dirs rather than aborting the whole walk
		}
		if !d.IsDir() || walked == root {
			return nil
		}
		if _, statErr := os.Stat(filepath.Join(walked, ".git")); statErr != nil {
			return nil // not a repo root; keep descending
		}
		rel, relErr := filepath.Rel(root, walked)
		if relErr != nil {
			return filepath.SkipDir
		}
		path := filepath.Join(base, rel)
		key := filepath.ToSlash(rel)
		stats := gitStats(path)
		repos = append(repos, domain.Repo{
			Name:             filepath.Base(path),
			Path:             key,
			AbsPath:          path,
			LastInteracted:   interactions[key],
			LocalBranches:    stats.branches,
			UnpushedCommits:  stats.unpushed,
			UncommittedFiles: stats.uncommitted,
		})
		return filepath.SkipDir // don't descend into a repo
	})
	return repos, err
}

// Remove deletes a repo directory and prunes now-empty namespace parents up to
// (but not including) baseDir. It refuses any path that isn't strictly inside
// baseDir.
func Remove(baseDir, absPath string) error {
	if !isInside(baseDir, absPath) {
		return fmt.Errorf("refusing to delete %s: not inside %s", absPath, baseDir)
	}
	if err := os.RemoveAll(absPath); err != nil {
		return err
	}
	dir := filepath.Dir(absPath)
	for isInside(baseDir, dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}
		if err := os.Remove(dir); err != nil {
			break
		}
		dir = filepath.Dir(dir)
	}
	return nil
}

// isInside reports whether path is strictly below dir.
func isInside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

// repoStats holds the local git signals shown in the repo list.
type repoStats struct {
	branches    int
	unpushed    int
	uncommitted int
}

// gitStats inspects a repo's local state without touching the network. Failures
// (not a git repo, git missing) yield a zero-value result rather than aborting
// the whole listing.
func gitStats(dir string) repoStats {
	// One line per ref under refs/heads.
	branches := gitOutput(dir, "for-each-ref", "--format=%(refname)", "refs/heads")
	// Commits reachable from any local branch but no remote-tracking ref. With
	// no remotes configured, --remotes is empty, so every commit on a branch
	// counts — correct, since nothing is backed up anywhere.
	unpushed := gitOutput(dir, "rev-list", "--count", "--branches", "--not", "--remotes")
	// One line per changed path: staged, unstaged, and untracked alike.
	changes := gitOutput(dir, "status", "--porcelain")

	unpushedCount, _ := strconv.Atoi(strings.TrimSpace(unpushed)) // 0 when git failed
	return repoStats{
		branches:    strings.Count(branches, "\n"),
		unpushed:    unpushedCount,
		uncommitted: strings.Count(changes, "\n"),
	}
}

// gitOutput returns what git prints for args in dir, or "" if it fails.
func gitOutput(dir string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// FirstLine returns the first line of s with surrounding whitespace trimmed,
// for turning a command's output into a one-line error.
func FirstLine(s string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return first
}
