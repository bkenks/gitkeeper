package events

import "github.com/bkenks/gitkeeper/internal/domain"

type ReposRefreshed struct{ Repos []domain.Repo }

func (ReposRefreshed) isEvent() {}
