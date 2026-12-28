package commands

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeGit puts a git that runs script first on PATH.
func fakeGit(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPullTimesOutWhenAChildOutlivesGit(t *testing.T) {
	fakeGit(t, "sleep 10 &\nwait\n")

	start := time.Now()
	result := pullRepo(t.TempDir(), 200*time.Millisecond)

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("pull returned after %v, want soon after the timeout", elapsed)
	}
	if want := "timed out after 200ms"; result.Reason != want {
		t.Errorf("Reason = %q, want %q", result.Reason, want)
	}
}

func TestPullThatLeavesAChildRunningStillSucceeds(t *testing.T) {
	fakeGit(t, "echo Already up to date.\nsleep 10 &\n")

	if result := pullRepo(t.TempDir(), 8*time.Second); result.Reason != "" {
		t.Errorf("Reason = %q, want none for a pull that succeeded", result.Reason)
	}
}

func TestPullThatFailsSilentlyHasAReason(t *testing.T) {
	fakeGit(t, "exit 1\n")

	if result := pullRepo(t.TempDir(), 8*time.Second); result.Reason == "" {
		t.Error("a failed pull with no output passed for a success")
	}
}
