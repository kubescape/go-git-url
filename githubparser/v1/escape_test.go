package v1

import (
	"testing"

	"github.com/kubescape/go-git-url/apis/githubapi"
	"github.com/stretchr/testify/assert"
)

// refRecorder records the ref that the parser passes to the API
type refRecorder struct {
	*githubapi.MockGitHubAPI
	treeRef, commitRef string
}

func (r *refRecorder) GetRepoTree(owner, repo, branch string, headers *githubapi.Headers) (*githubapi.Tree, error) {
	r.treeRef = branch
	return &githubapi.Tree{}, nil
}

func (r *refRecorder) GetLatestCommit(owner, repo, branch string, headers *githubapi.Headers) (*githubapi.Commit, error) {
	r.commitRef = branch
	return &githubapi.Commit{}, nil
}

func TestRefIsEscapedOnce(t *testing.T) {
	tests := []struct{ url, ref, escaped string }{
		{"https://github.com/o/r/tree/fix-%2312", "fix-#12", "fix-%2312"},
		{"https://github.com/o/r/tree/refs/heads/fix-%2312", "refs/heads/fix-#12", "refs/heads/fix-%2312"},
		{"https://github.com/o/r/tree/50%25", "50%", "50%25"},
		{"https://github.com/o/r/tree/a%2523b", "a%23b", "a%2523b"}, // the name itself has %23
		{"https://github.com/o/r/tree/main", "main", "main"},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			api := &refRecorder{}
			gh.gitHubAPI = api

			_, err = gh.GetTree()
			assert.NoError(t, err)
			_, err = gh.GetLatestCommit()
			assert.NoError(t, err)

			assert.Equal(t, tt.ref, gh.GetRef())
			assert.Equal(t, tt.escaped, api.treeRef)
			assert.Equal(t, tt.escaped, api.commitRef)
		})
	}
}

func TestRawFileURLsAreEscapedOnce(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/fix-%2312")
	assert.NoError(t, err)

	base := "https://raw.githubusercontent.com/o/r/fix-%2312/"
	assert.Equal(t, []string{
		base + "docs/a.yaml",
		base + "docs/a%23b.yaml",
		base + "docs/a%3Fb.yaml",
		base + "docs/100%25.yaml",
		base + "docs/a%2523b.yaml", // the file name itself has %23
	}, gh.pathsToURLs([]string{
		"docs/a.yaml",
		"docs/a#b.yaml",
		"docs/a?b.yaml",
		"docs/100%.yaml",
		"docs/a%23b.yaml",
	}))
}
