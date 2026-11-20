package events

import "github.com/bkenks/gitkeeper/internal/repomgr"

// CloneRepoExec reports the result of one repo clone.
type CloneRepoExec struct {
	Clone repomgr.Clone
	Err   error
}

func (CloneRepoExec) isEvent() {}
