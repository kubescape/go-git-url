package v1

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kubescape/go-git-url/apis/githubapi"
	"github.com/stretchr/testify/assert"
)

// The repository o/r in these tests has a branch and a tag that are both named
// release, with different content. A URL that names refs/heads/release or
// refs/tags/release must get the content of that ref, not of the other one.

// What a bare "release" resolves to is up to GitHub; here it is the branch.
var sameNamedRefs = map[string]string{
	"refs/heads/feature/foo%25zz%231": "escaped-branch",
	"refs/heads/feature/foo":          "feature-branch",
	"refs/tags/release/v1":            "release-tag",
	"refs/heads/release":              "branch",
	"refs/tags/release":               "tag",
	"release":                         "branch",
}

type sameNamedRefsAPI struct{ githubapi.MockGitHubAPI }

func (*sameNamedRefsAPI) GetRepoTree(owner, repo, ref string, headers *githubapi.Headers) (*githubapi.Tree, error) {
	name, ok := sameNamedRefs[ref]
	if !ok {
		return nil, fmt.Errorf("no ref %q", ref)
	}
	return &githubapi.Tree{InnerTrees: []githubapi.InnerTree{{Path: name + ".yaml", Type: githubapi.ObjectTypeFile}}}, nil
}

func (*sameNamedRefsAPI) GetLatestCommit(owner, repo, ref string, headers *githubapi.Headers) (*githubapi.Commit, error) {
	name, ok := sameNamedRefs[ref]
	if !ok {
		return nil, fmt.Errorf("no ref %q", ref)
	}
	return &githubapi.Commit{SHA: name + "-sha"}, nil
}

// sameNamedRefsRawHost serves raw.githubusercontent.com for o/r.
type sameNamedRefsRawHost struct{}

func (sameNamedRefsRawHost) RoundTrip(req *http.Request) (*http.Response, error) {
	status, body := http.StatusNotFound, "404: Not Found"
	if req.URL.Host == githubapi.RAW_HOST {
		for ref, name := range sameNamedRefs {
			if req.URL.Path == "/o/r/"+ref+"/config.yaml" {
				status, body = http.StatusOK, "from the "+name
			}
		}
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func TestGetRef(t *testing.T) {
	tests := []struct {
		url    string
		branch string
		tag    string
		ref    string
	}{
		{"https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "", "release", "refs/tags/release"},
		{"https://raw.githubusercontent.com/o/r/refs/heads/release/config.yaml", "release", "", "refs/heads/release"},
		{"https://github.com/o/r/raw/refs/tags/release/config.yaml", "", "release", "refs/tags/release"},
		{"https://github.com/o/r/blob/refs/tags/release/config.yaml", "", "release", "refs/tags/release"},
		{"https://github.com/o/r/tree/refs/tags/release", "", "release", "refs/tags/release"},
		{"https://github.com/o/r/tree/refs/heads/release", "release", "", "refs/heads/release"},
		// Without the full ref, the ref is the branch name
		{"https://raw.githubusercontent.com/o/r/release/config.yaml", "release", "", "release"},
		{"https://github.com/o/r/blob/release/config.yaml", "release", "", "release"},
		{"https://github.com/o/r", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			assert.Equal(t, tt.branch, gh.GetBranchName())
			assert.Equal(t, tt.tag, gh.GetTag())
			assert.Equal(t, tt.ref, gh.GetRef())
		})
	}
}

func TestGetRefFollowsTheBranchSetLater(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/refs/tags/release")
	assert.NoError(t, err)
	gh.SetBranchName("main")
	assert.Equal(t, "main", gh.GetRef())
	assert.Equal(t, "", gh.GetTag())

	gh, err = NewGitHubParserWithURL("https://github.com/o/r/tree/refs/tags/release")
	assert.NoError(t, err)
	assert.NoError(t, gh.Parse("https://github.com/o/r/tree/main"))
	assert.Equal(t, "main", gh.GetRef())
	assert.Equal(t, "", gh.GetTag())
}

// Kubescape clones a repository at the branch GetBranchName, or at the tag of
// that name when there is no such branch. When GetBranchName is empty, it clones
// at the tag GetTag. This looks up the same refs in a real repository with a
// branch and a tag named release.
func TestSameNamedBranchAndTagClone(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{
			"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false",
		}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	commit := func(content string) {
		assert.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o600))
		for _, args := range [][]string{{"add", "config.yaml"}, {"commit", "-m", content}} {
			out, err := git(args...)
			assert.NoError(t, err, out)
		}
	}
	mustGit := func(args ...string) {
		out, err := git(args...)
		assert.NoError(t, err, out)
	}
	mustGit("init")
	// The first branch is named here, since "git init" takes its name from the
	// init.defaultBranch of the user. A user's "release" made the checkout fail.
	mustGit("symbolic-ref", "HEAD", "refs/heads/main")
	commit("from the tag")
	mustGit("tag", "release")
	mustGit("checkout", "-b", "release")
	commit("from the branch")
	mustGit("checkout", "-b", "other")
	commit("from the default branch")

	clone := func(gh *GitHubURL) string {
		refs := []string{"HEAD"}
		if gh.GetBranchName() != "" {
			refs = []string{"refs/heads/" + gh.GetBranchName(), "refs/tags/" + gh.GetBranchName()}
		} else if gh.GetTag() != "" {
			refs = []string{"refs/tags/" + gh.GetTag()}
		}
		for _, ref := range refs {
			if _, err := git("rev-parse", "--verify", ref); err == nil {
				content, err := git("show", ref+":config.yaml")
				assert.NoError(t, err, content)
				return content
			}
		}
		return "not found"
	}

	tests := []struct {
		url     string
		content string
	}{
		{"https://github.com/o/r/raw/refs/tags/release/config.yaml", "from the tag"},
		{"https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "from the tag"},
		{"https://github.com/o/r/tree/refs/tags/release", "from the tag"},
		{"https://github.com/o/r/raw/refs/heads/release/config.yaml", "from the branch"},
		{"https://github.com/o/r/blob/release/config.yaml", "from the branch"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			assert.Equal(t, tt.content, clone(gh))
		})
	}
}

func TestSameNamedBranchAndTagTreeAndCommit(t *testing.T) {
	tests := []struct {
		url  string
		from string
	}{
		{"https://github.com/o/r/tree/refs/tags/release", "tag"},
		{"https://github.com/o/r/tree/refs/heads/release", "branch"},
		{"https://github.com/o/r/raw/refs/tags/release", "tag"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh := &GitHubURL{gitHubAPI: &sameNamedRefsAPI{}, host: githubapi.DEFAULT_HOST}
			assert.NoError(t, gh.Parse(tt.url))

			files, err := gh.ListFilesNames()
			assert.NoError(t, err)
			assert.Equal(t, []string{tt.from + ".yaml"}, files)

			commit, err := gh.GetLatestCommit()
			assert.NoError(t, err)
			assert.Equal(t, tt.from+"-sha", commit.SHA)
		})
	}
}

func TestSameNamedBranchAndTagDownload(t *testing.T) {
	defaultTransport := http.DefaultTransport
	http.DefaultTransport = sameNamedRefsRawHost{}
	t.Cleanup(func() { http.DefaultTransport = defaultTransport })

	tests := []struct {
		url         string
		downloadURL string
		content     string
	}{
		{"https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "from the tag"},
		{"https://github.com/o/r/raw/refs/tags/release/config.yaml", "https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "from the tag"},
		{"https://github.com/o/r/blob/refs/tags/release/config.yaml", "https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "from the tag"},
		{"https://raw.githubusercontent.com/o/r/refs/heads/release/config.yaml", "https://raw.githubusercontent.com/o/r/refs/heads/release/config.yaml", "from the branch"},
		{"https://github.com/o/r/blob/release/config.yaml", "https://raw.githubusercontent.com/o/r/release/config.yaml", "from the branch"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh := &GitHubURL{gitHubAPI: &sameNamedRefsAPI{}, host: githubapi.DEFAULT_HOST}
			assert.NoError(t, gh.Parse(tt.url))

			files, errs := gh.DownloadAllFiles()
			assert.Empty(t, errs)
			assert.Equal(t, map[string][]byte{tt.downloadURL: []byte(tt.content)}, files)
		})
	}
}
