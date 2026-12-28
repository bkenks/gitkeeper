package domain

import (
	"cmp"
	"slices"
	"strings"
)

// SortMode is the ordering applied to the repo list.
type SortMode string

const (
	// SortRecent puts the most recently opened repos first, never-opened last.
	SortRecent SortMode = "recent"
	// SortNameAsc orders by repo name, A→Z.
	SortNameAsc SortMode = "name-asc"
	// SortNameDesc orders by repo name, Z→A.
	SortNameDesc SortMode = "name-desc"
	// SortNamespace groups by namespace, then orders by name inside it.
	SortNamespace SortMode = "namespace"
)

// SortModes is every mode, in the order the repo list cycles through them.
var SortModes = []SortMode{SortRecent, SortNameAsc, SortNameDesc, SortNamespace}

var sortLabels = map[SortMode]string{
	SortRecent:    "recent",
	SortNameAsc:   "name a-z",
	SortNameDesc:  "name z-a",
	SortNamespace: "namespace",
}

// Label is the short name shown in the list title and settings screen.
func (s SortMode) Label() string { return sortLabels[ParseSortMode(s)] }

// Next returns the mode after s in the cycle, wrapping at the end. An
// unrecognized mode, whose index is -1, cycles to the first one.
func (s SortMode) Next() SortMode {
	return SortModes[(slices.Index(SortModes, s)+1)%len(SortModes)]
}

// ParseSortMode maps a persisted value onto a known mode, falling back to the
// default for anything unrecognized.
func ParseSortMode(s SortMode) SortMode {
	if slices.Contains(SortModes, s) {
		return s
	}
	return SortRecent
}

// SortRepos orders repos in place by the given mode.
func SortRepos(repos []Repo, mode SortMode) {
	slices.SortStableFunc(repos, func(a, b Repo) int {
		switch mode {
		case SortNameAsc:
			return compareNames(a, b)
		case SortNameDesc:
			return compareNames(b, a)
		case SortNamespace:
			return cmp.Or(compareFold(a.Namespace(), b.Namespace()), compareNames(a, b))
		default:
			// Recency: newest first, with never-opened repos falling to the end.
			return cmp.Or(b.LastInteracted.Compare(a.LastInteracted), compareNames(a, b))
		}
	})
}

// compareNames compares repo names case-insensitively, falling back to the full
// path so two repos of the same name keep a stable order.
func compareNames(a, b Repo) int {
	return cmp.Or(compareFold(a.Name, b.Name), strings.Compare(a.Path, b.Path))
}

func compareFold(a, b string) int {
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}
