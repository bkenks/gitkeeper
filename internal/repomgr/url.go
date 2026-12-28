// Package repomgr is gitkeeper's native replacement for ghq: it parses clone
// URLs, decides on-disk locations (<baseDir>/<namespace>/<repo>), and reads
// each repo's local git state.
package repomgr

import (
	"fmt"
	"regexp"
	"strings"
)

// urlForms are the clone URLs gitkeeper accepts, each capturing the repo's
// path. A URL is read as the first form it matches.
var urlForms = []*regexp.Regexp{
	// scheme URL: https://host/ns/repo  or  ssh://git@host[:port]/ns/repo
	regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://(?:[^@/]+@)?[^:/]+(?::\d+)?/(.+?)(?:\.git)?/?$`),
	// scp-like syntax: git@host:namespace/repo(.git)
	regexp.MustCompile(`^(?:[^@]+@)?[^:/]+:(.+?)(?:\.git)?/?$`),
}

// Clone is a repo about to be cloned: the URL as the user gave it, which git
// clones from directly, and the key ("<namespace>/<repo>") it is stored under.
type Clone struct {
	URL string
	Key string
}

// NewClone parses an https, http, ssh:// or scp-like (git@host:ns/repo) URL.
func NewClone(raw string) (Clone, error) {
	raw = strings.TrimSpace(raw)
	for _, form := range urlForms {
		if m := form.FindStringSubmatch(raw); m != nil {
			key, err := repoKey(m[1])
			if err != nil {
				return Clone{}, err
			}
			return Clone{URL: raw, Key: key}, nil
		}
	}
	return Clone{}, fmt.Errorf("unrecognized git url: %q", raw)
}

// repoKey cleans a URL's path into a repo key. Empty, "." and ".." segments are
// rejected, since the key becomes a path under the base dir.
func repoKey(p string) (string, error) {
	p = strings.TrimPrefix(strings.TrimSuffix(p, "/"), "/")
	p = strings.TrimSuffix(p, ".git")
	for _, s := range strings.Split(p, "/") {
		if s == "" || s == "." || s == ".." {
			return "", fmt.Errorf("url path %q has an empty, . or .. segment", p)
		}
	}
	return p, nil
}
