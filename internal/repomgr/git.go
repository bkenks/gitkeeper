package repomgr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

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
		repos = append(repos, domain.Repo{
			Name:           filepath.Base(path),
			Path:           key,
			AbsPath:        path,
			LastInteracted: interactions[key],
		})
		return filepath.SkipDir // don't descend into a repo
	})
	if err != nil {
		return nil, err
	}
	addGitStats(repos)
	return repos, nil
}

// addGitStats fills in each repo's git state, reading one repo per CPU at a
// time since nearly all of a scan is spent waiting on git processes.
func addGitStats(repos []domain.Repo) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i := range repos {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			repo := &repos[i]
			stats, err := gitStats(repo.AbsPath)
			repo.LocalBranches = stats.branches
			repo.UnpushedCommits = stats.unpushed
			repo.UncommittedFiles = stats.uncommitted
			repo.StatsFailed = err != nil
		})
	}
	wg.Wait()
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

// gitStats inspects a repo's local state without touching the network. It fails
// if any part can't be read, since a missing count would pass for a clean repo.
func gitStats(dir string) (repoStats, error) {
	// One line per ref under refs/heads.
	branches, err := gitOutput(dir, "for-each-ref", "--format=%(refname)", "refs/heads")
	if err != nil {
		return repoStats{}, err
	}
	// Commits reachable from any local branch but no remote-tracking ref. With
	// no remotes configured, --remotes is empty, so every commit on a branch
	// counts — correct, since nothing is backed up anywhere.
	unpushed, err := gitOutput(dir, "rev-list", "--count", "--branches", "--not", "--remotes")
	if err != nil {
		return repoStats{}, err
	}
	unpushedCount, err := strconv.Atoi(strings.TrimSpace(unpushed))
	if err != nil {
		return repoStats{}, err
	}
	// One line per changed path: staged, unstaged, and untracked alike.
	changes, err := gitOutput(dir, "status", "--porcelain")
	if err != nil {
		return repoStats{}, err
	}
	return repoStats{
		branches:    strings.Count(branches, "\n"),
		unpushed:    unpushedCount,
		uncommitted: strings.Count(changes, "\n"),
	}, nil
}

// gitOutput returns what git prints for args in dir.
func gitOutput(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return string(out), err
}

// FirstLine returns the first line of s with surrounding whitespace trimmed,
// for turning a command's output into a one-line error.
func FirstLine(s string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return first
}
