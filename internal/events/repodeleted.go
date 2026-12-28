package events

import "github.com/bkenks/gitkeeper/internal/domain"

// DeleteRequested asks to delete Repo, once confirmed if the config says so.
type DeleteRequested struct{ Repo domain.Repo }

func (DeleteRequested) isEvent() {}

// RepoDeleted reports the result of deleting the repo stored under Key.
type RepoDeleted struct {
	Key string
	Err error
}

func (RepoDeleted) isEvent() {}
