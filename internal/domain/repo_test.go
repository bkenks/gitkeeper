package domain

import "testing"

func TestGitStatsLabel(t *testing.T) {
	tests := []struct {
		repo Repo
		want string
	}{
		{Repo{}, ""},
		{Repo{LocalBranches: 1}, "1 branch"},
		{
			Repo{LocalBranches: 2, UnpushedCommits: 3, UncommittedFiles: 1},
			"2 branches, 3 unpushed, 1 uncommitted file",
		},
		{Repo{StatsFailed: true}, "couldn't read git state"},
	}
	for _, tt := range tests {
		if got := tt.repo.GitStatsLabel(); got != tt.want {
			t.Errorf("%+v: label = %q, want %q", tt.repo, got, tt.want)
		}
	}
}
