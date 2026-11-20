// Package repomgr is gitkeeper's native replacement for ghq: it parses clone
// URLs, decides on-disk locations (<baseDir>/<namespace>/<repo>), and reads
// each repo's local git state.
package repomgr

import (
	"fmt"
	"regexp"
	"strings"
)

// RepoURL is a parsed git remote, split into the parts gitkeeper cares about.
type RepoURL struct {
	Host      string // e.g. github.com
	Namespace string // e.g. bkenks, or group/subgroup for nested namespaces
	Name      string // repo name, without .git
}

// Key is the namespace-qualified identifier used as the map key in config and
// as the on-disk path suffix: "<namespace>/<name>".
func (u RepoURL) Key() string {
	if u.Namespace == "" {
		return u.Name
	}
	return u.Namespace + "/" + u.Name
}

var (
	// scp-like syntax: git@host:namespace/repo(.git)
	scpRe = regexp.MustCompile(`^(?:([^@]+)@)?([^:/]+):(.+?)(?:\.git)?/?$`)
	// scheme URL: https://host/ns/repo  or  ssh://git@host[:port]/ns/repo
	urlRe = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.-]*)://(?:[^@/]+@)?([^:/]+)(?::\d+)?/(.+?)(?:\.git)?/?$`)
)

// ParseRepoURL parses https, http, ssh:// and scp-like (git@host:ns/repo) forms.
func ParseRepoURL(raw string) (RepoURL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return RepoURL{}, fmt.Errorf("empty url")
	}

	if m := urlRe.FindStringSubmatch(raw); m != nil {
		ns, name, err := splitPath(m[3])
		if err != nil {
			return RepoURL{}, err
		}
		return RepoURL{Host: m[2], Namespace: ns, Name: name}, nil
	}

	if m := scpRe.FindStringSubmatch(raw); m != nil {
		ns, name, err := splitPath(m[3])
		if err != nil {
			return RepoURL{}, err
		}
		return RepoURL{Host: m[2], Namespace: ns, Name: name}, nil
	}

	return RepoURL{}, fmt.Errorf("unrecognized git url: %q", raw)
}

// splitPath separates "group/subgroup/repo" into namespace + repo name. Empty,
// "." and ".." segments are rejected, since the result becomes both a config
// key and a path under the base dir.
func splitPath(p string) (namespace, name string, err error) {
	p = strings.TrimPrefix(strings.TrimSuffix(p, "/"), "/")
	p = strings.TrimSuffix(p, ".git")
	segments := strings.Split(p, "/")
	for _, s := range segments {
		if s == "" || s == "." || s == ".." {
			return "", "", fmt.Errorf("url path %q has an empty, . or .. segment", p)
		}
	}
	last := len(segments) - 1
	return strings.Join(segments[:last], "/"), segments[last], nil
}

// Clone is a repo about to be cloned: the URL as the user gave it, which git
// clones from directly, and the key ("<namespace>/<repo>") it is stored under.
type Clone struct {
	URL string
	Key string
}

// NewClone parses raw into a Clone.
func NewClone(raw string) (Clone, error) {
	u, err := ParseRepoURL(raw)
	if err != nil {
		return Clone{}, err
	}
	return Clone{URL: strings.TrimSpace(raw), Key: u.Key()}, nil
}
