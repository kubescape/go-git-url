package v1

import (
	"fmt"
	"strings"
)

// ResolveRef separates a GitHub URL's revision from its path using the
// repository's full refs (refs/heads/... and refs/tags/...). Call it after
// Parse and before reading the revision or fetching files. It does no I/O.
//
// The longest matching name wins. Explicit namespaces are binding. For a
// short name shared by a branch and a tag, prefer the branch. A file URL
// must leave at least one component for the file. No match leaves the
// parser unchanged and returns an error. You can resolve again with a
// refreshed list. Only a namespace specified in the URL restricts it.
func (gh *GitHubURL) ResolveRef(refs []string) error {
	const heads, tags = "refs/heads/", "refs/tags/"
	name := gh.branch
	if gh.tag != "" {
		name = gh.tag
	}
	if name == "" {
		return fmt.Errorf("URL has no revision to resolve")
	}
	if gh.path != "" {
		name += "/" + gh.path
	}

	var best, bestRef string
	for _, ref := range refs {
		if !strings.HasPrefix(ref, gh.refNamespace) {
			continue
		}
		var candidate string
		switch {
		case strings.HasPrefix(ref, heads):
			candidate = strings.TrimPrefix(ref, heads)
		case strings.HasPrefix(ref, tags):
			candidate = strings.TrimPrefix(ref, tags)
		default:
			continue
		}
		if candidate == "" || len(candidate) < len(best) {
			continue
		}
		if len(candidate) == len(best) && strings.HasPrefix(ref, tags) {
			continue
		}
		if (name == candidate && !gh.isFile) || strings.HasPrefix(name, candidate+"/") {
			best, bestRef = candidate, ref
		}
	}
	if best == "" {
		return fmt.Errorf("no matching branch or tag for %q", name)
	}

	gh.ref = bestRef
	gh.path = strings.TrimPrefix(strings.TrimPrefix(name, best), "/")
	gh.branch, gh.tag = "", ""
	if strings.HasPrefix(bestRef, tags) {
		gh.tag = best
	} else {
		gh.branch = best
	}
	return nil
}
