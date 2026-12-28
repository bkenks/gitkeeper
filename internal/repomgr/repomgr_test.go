package repomgr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bkenks/gitkeeper/internal/config"
)

func TestNewCloneKeysByNamespaceAndName(t *testing.T) {
	for url, want := range map[string]string{
		"https://github.com/bkenks/gitkeeper.git":            "bkenks/gitkeeper",
		"https://github.com/bkenks/gitkeeper":                "bkenks/gitkeeper",
		"https://github.com/bkenks/gitkeeper/":               "bkenks/gitkeeper",
		"git@github.com:bkenks/gitkeeper.git":                "bkenks/gitkeeper",
		"ssh://git@fj.homektb.com/bkenks/gitkeeper.git":      "bkenks/gitkeeper",
		"ssh://git@fj.homektb.com:2222/bkenks/gitkeeper.git": "bkenks/gitkeeper",
		"https://gitlab.com/group/subgroup/proj.git":         "group/subgroup/proj",
		"git@github.com:solo.git":                            "solo",
	} {
		clone, err := NewClone(url)
		if err != nil {
			t.Errorf("%s: %v", url, err)
		}
		if clone.Key != want {
			t.Errorf("%s: key = %q, want %q", url, clone.Key, want)
		}
	}
}

func TestNewCloneKeepsTheURLAsGiven(t *testing.T) {
	clone, err := NewClone("  git@github.com:bkenks/gitkeeper.git \n")
	if err != nil {
		t.Fatal(err)
	}
	want := Clone{URL: "git@github.com:bkenks/gitkeeper.git", Key: "bkenks/gitkeeper"}
	if clone != want {
		t.Errorf("NewClone = %+v, want %+v", clone, want)
	}
	if _, err := NewClone("not a url"); err == nil {
		t.Error("NewClone accepted a string that isn't a git URL")
	}
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %s: %s", strings.Join(args, " "), out)
	}
}

func TestListReportsEachReposOwnStats(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	base := t.TempDir()
	for i := range 20 {
		dir := initRepo(t, base, fmt.Sprintf("me/repo%d", i))
		for file := range i {
			if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(file)), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	broken := initRepo(t, base, "me/broken")
	if err := os.WriteFile(filepath.Join(broken, ".git", "index"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}

	repos, err := List(config.Config{ReposDir: base})
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 21 {
		t.Fatalf("List found %d repos, want 21", len(repos))
	}
	for _, repo := range repos {
		if repo.StatsFailed != (repo.Name == "broken") {
			t.Errorf("%s: StatsFailed = %v", repo.Name, repo.StatsFailed)
		}
		if want := fmt.Sprintf("repo%d", repo.UncommittedFiles); !repo.StatsFailed && repo.Name != want {
			t.Errorf("%s has %d uncommitted files, which are %s's", repo.Name, repo.UncommittedFiles, want)
		}
	}
}

func mustStats(t *testing.T, dir string) repoStats {
	t.Helper()
	stats, err := gitStats(dir)
	if err != nil {
		t.Fatal(err)
	}
	return stats
}

func TestGitStats(t *testing.T) {
	dir := t.TempDir()
	mustGit(t, dir, "init")
	mustGit(t, dir, "config", "user.email", "t@example.com")
	mustGit(t, dir, "config", "user.name", "T")

	// Fresh repo, no commits yet: no branches, nothing unpushed, clean.
	if s := mustStats(t, dir); s.branches != 0 || s.unpushed != 0 || s.uncommitted != 0 {
		t.Fatalf("empty repo: got %+v", s)
	}

	// One commit on the default branch, no remote: 1 branch, 1 unpushed, clean.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, dir, "add", "a.txt")
	mustGit(t, dir, "commit", "-m", "first")
	if s := mustStats(t, dir); s.branches != 1 || s.unpushed != 1 || s.uncommitted != 0 {
		t.Fatalf("after commit: got %+v", s)
	}

	// Second branch, one modified file and one untracked file: 2 branches, 2
	// uncommitted paths. Untracked files count too — a wipe loses them as well.
	mustGit(t, dir, "branch", "feature")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := mustStats(t, dir); s.branches != 2 || s.uncommitted != 2 {
		t.Fatalf("two branches + two uncommitted: got %+v", s)
	}
}
