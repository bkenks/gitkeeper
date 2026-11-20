package repomgr

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRepoURL(t *testing.T) {
	cases := []struct {
		in                  string
		host, ns, name, key string
	}{
		{"https://github.com/bkenks/gitkeeper.git", "github.com", "bkenks", "gitkeeper", "bkenks/gitkeeper"},
		{"https://github.com/bkenks/gitkeeper", "github.com", "bkenks", "gitkeeper", "bkenks/gitkeeper"},
		{"git@github.com:bkenks/gitkeeper.git", "github.com", "bkenks", "gitkeeper", "bkenks/gitkeeper"},
		{"ssh://git@fj.homektb.com/bkenks/gitkeeper.git", "fj.homektb.com", "bkenks", "gitkeeper", "bkenks/gitkeeper"},
		{"ssh://git@fj.homektb.com:2222/bkenks/gitkeeper.git", "fj.homektb.com", "bkenks", "gitkeeper", "bkenks/gitkeeper"},
		{"https://gitlab.com/group/subgroup/proj.git", "gitlab.com", "group/subgroup", "proj", "group/subgroup/proj"},
	}
	for _, c := range cases {
		u, err := ParseRepoURL(c.in)
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if u.Host != c.host || u.Namespace != c.ns || u.Name != c.name {
			t.Errorf("%s: got %+v", c.in, u)
		}
		if u.Key() != c.key {
			t.Errorf("%s: key=%q want %q", c.in, u.Key(), c.key)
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

func TestGitStats(t *testing.T) {
	dir := t.TempDir()
	mustGit(t, dir, "init")
	mustGit(t, dir, "config", "user.email", "t@example.com")
	mustGit(t, dir, "config", "user.name", "T")

	// Fresh repo, no commits yet: no branches, nothing unpushed, clean.
	if s := gitStats(dir); s.branches != 0 || s.unpushed != 0 || s.uncommitted != 0 {
		t.Fatalf("empty repo: got %+v", s)
	}

	// One commit on the default branch, no remote: 1 branch, 1 unpushed, clean.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, dir, "add", "a.txt")
	mustGit(t, dir, "commit", "-m", "first")
	if s := gitStats(dir); s.branches != 1 || s.unpushed != 1 || s.uncommitted != 0 {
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
	if s := gitStats(dir); s.branches != 2 || s.uncommitted != 2 {
		t.Fatalf("two branches + two uncommitted: got %+v", s)
	}
}
