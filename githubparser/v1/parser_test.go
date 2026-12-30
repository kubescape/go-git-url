package v1

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	urlA = "https://github.com/kubescape/go-git-url"
	urlB = "https://github.com/kubescape/go-git-url/blob/master/files/file0.json"
	urlC = "https://github.com/kubescape/go-git-url/tree/master/files"
	urlD = "https://raw.githubusercontent.com/kubescape/go-git-url/master/files/file0.json"
	urlE = "git@github.com:kubescape/go-git-url.git"
	urlF = "git@github.com:foobar/kubescape/go-git-url.git"
	urlG = "https://www.github.com/kubescape/go-git-url"
)

func TestNewGitHubParserWithURL(t *testing.T) {
	{
		gh, err := NewGitHubParserWithURL(urlA)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "github", gh.GetProvider())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, urlA, gh.GetURL().String())
		assert.Equal(t, "", gh.GetBranchName())
		assert.Equal(t, "", gh.GetPath())
	}
	{
		gh, err := NewGitHubParserWithURL(urlB)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, "master", gh.GetBranchName())
		assert.Equal(t, "files/file0.json", gh.GetPath())
		assert.Equal(t, urlA, gh.GetURL().String())
	}
	{
		gh, err := NewGitHubParserWithURL(urlC)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, "master", gh.GetBranchName())
		assert.Equal(t, "files", gh.GetPath())
		assert.Equal(t, urlA, gh.GetURL().String())
	}
	{
		gh, err := NewGitHubParserWithURL(urlD)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, "master", gh.GetBranchName())
		assert.Equal(t, "files/file0.json", gh.GetPath())
		assert.Equal(t, urlA, gh.GetURL().String())
	}
	{
		gh, err := NewGitHubParserWithURL(urlE)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, urlA, gh.GetURL().String())
		assert.Equal(t, "", gh.GetBranchName())
		assert.Equal(t, "", gh.GetPath())
	}
	{
		assert.NotPanics(t, func() {
			_, _ = NewGitHubParserWithURL(urlF)
		})
	}
	{
		gh, err := NewGitHubParserWithURL(urlG)
		assert.NoError(t, err)
		assert.Equal(t, "github.com", gh.GetHostName())
		assert.Equal(t, "kubescape", gh.GetOwnerName())
		assert.Equal(t, "go-git-url", gh.GetRepoName())
		assert.Equal(t, urlA, gh.GetURL().String())
		assert.Equal(t, "", gh.GetBranchName())
		assert.Equal(t, "", gh.GetPath())
	}
}

func TestNewGitHubParserWithRawAndRefURLs(t *testing.T) {
	tests := []struct {
		url    string
		branch string
		path   string
		isFile bool
	}{
		// The link behind GitHub's Raw button, before and after its redirect
		{"https://github.com/kubescape/go-git-url/raw/refs/heads/master/files/file0.json", "master", "files/file0.json", true},
		{"https://raw.githubusercontent.com/kubescape/go-git-url/refs/heads/master/files/file0.json", "master", "files/file0.json", true},
		{"https://github.com/kubescape/go-git-url/raw/master/files/file0.json", "master", "files/file0.json", true},
		{"https://raw.githubusercontent.com/kubescape/go-git-url/refs/tags/v0.0.30/files/file0.json", "", "files/file0.json", true},
		{"https://github.com/kubescape/go-git-url/blob/refs/heads/master/files/file0.json", "master", "files/file0.json", true},
		{"https://github.com/kubescape/go-git-url/tree/refs/heads/master/files", "master", "files", false},
		// A branch named raw, blob, tree or refs is still a branch
		{"https://raw.githubusercontent.com/kubescape/go-git-url/raw/files/file0.json", "raw", "files/file0.json", true},
		{"https://raw.githubusercontent.com/kubescape/go-git-url/blob/files/file0.json", "blob", "files/file0.json", true},
		{"https://raw.githubusercontent.com/kubescape/go-git-url/tree/files/file0.json", "tree", "files/file0.json", true},
		{"https://github.com/kubescape/go-git-url/tree/refs/files", "refs", "files", false},
		// An explicit port does not change how the raw host is read
		{"https://raw.githubusercontent.com:443/kubescape/go-git-url/raw/files/file0.json", "raw", "files/file0.json", true},
		{"https://raw.githubusercontent.com:443/kubescape/go-git-url/master/files", "master", "files", true},
		// Host names are case-insensitive
		{"https://Raw.GithubUserContent.com/kubescape/go-git-url/raw/files/file0.json", "raw", "files/file0.json", true},
		// A Raw link that names no file is not a file, so its tree is looked up
		{"https://github.com/kubescape/go-git-url/raw/master", "master", "", false},
		{"https://github.com/kubescape/go-git-url/raw/refs/heads/master", "master", "", false},
		{"https://github.com/kubescape/go-git-url/raw", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			assert.Equal(t, "kubescape", gh.GetOwnerName())
			assert.Equal(t, "go-git-url", gh.GetRepoName())
			assert.Equal(t, tt.branch, gh.GetBranchName())
			assert.Equal(t, tt.path, gh.GetPath())
			assert.Equal(t, tt.isFile, gh.isFile)
			assert.Equal(t, urlA, gh.GetURL().String())
		})
	}
}

func TestParseReplacesEarlierURL(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/kubescape/go-git-url/raw/master/files/file0.json")
	assert.NoError(t, err)

	assert.NoError(t, gh.Parse("https://github.com/kubescape/kubescape"))
	assert.Equal(t, "kubescape", gh.GetOwnerName())
	assert.Equal(t, "kubescape", gh.GetRepoName())
	assert.Equal(t, "", gh.GetBranchName())
	assert.Equal(t, "", gh.GetPath())
	assert.False(t, gh.isFile)
}

func TestSetDefaultBranch(t *testing.T) {
	{
		gh, err := NewGitHubParserWithURL(urlA)
		assert.NoError(t, err)
		assert.NoError(t, gh.SetDefaultBranchName())
		assert.Equal(t, "master", gh.GetBranchName())
	}
	{
		gh, err := NewGitHubParserWithURL(strings.ReplaceAll(urlB, "master", "dev"))
		assert.NoError(t, err)
		assert.NoError(t, gh.SetDefaultBranchName())
		assert.Equal(t, "master", gh.GetBranchName())
	}
	{
		gh, err := NewGitHubParserWithURL(urlE)
		assert.NoError(t, err)
		assert.NoError(t, gh.SetDefaultBranchName())
		assert.Equal(t, "master", gh.GetBranchName())
	}
	{
		gh, err := NewGitHubParserWithURL(urlG)
		assert.NoError(t, err)
		assert.NoError(t, gh.SetDefaultBranchName())
		assert.Equal(t, "master", gh.GetBranchName())
	}
}
