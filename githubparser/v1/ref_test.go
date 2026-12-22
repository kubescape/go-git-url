package v1

import (
	"fmt"
	"io"
	"net/http"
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
	"refs/heads/release": "branch",
	"refs/tags/release":  "tag",
	"release":            "branch",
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
		ref    string
	}{
		{"https://raw.githubusercontent.com/o/r/refs/tags/release/config.yaml", "release", "refs/tags/release"},
		{"https://raw.githubusercontent.com/o/r/refs/heads/release/config.yaml", "release", "refs/heads/release"},
		{"https://github.com/o/r/raw/refs/tags/release/config.yaml", "release", "refs/tags/release"},
		{"https://github.com/o/r/blob/refs/tags/release/config.yaml", "release", "refs/tags/release"},
		{"https://github.com/o/r/tree/refs/heads/release", "release", "refs/heads/release"},
		// Without the full ref, the ref is the branch name
		{"https://raw.githubusercontent.com/o/r/release/config.yaml", "release", "release"},
		{"https://github.com/o/r/blob/release/config.yaml", "release", "release"},
		{"https://github.com/o/r", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			assert.Equal(t, tt.branch, gh.GetBranchName())
			assert.Equal(t, tt.ref, gh.GetRef())
		})
	}
}

func TestGetRefFollowsTheBranchSetLater(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/refs/tags/release")
	assert.NoError(t, err)
	gh.SetBranchName("main")
	assert.Equal(t, "main", gh.GetRef())

	gh, err = NewGitHubParserWithURL("https://github.com/o/r/tree/refs/tags/release")
	assert.NoError(t, err)
	assert.NoError(t, gh.Parse("https://github.com/o/r/tree/main"))
	assert.Equal(t, "main", gh.GetRef())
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
			assert.Equal(t, "release", gh.GetBranchName())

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
			assert.Equal(t, "release", gh.GetBranchName())

			files, errs := gh.DownloadAllFiles()
			assert.Empty(t, errs)
			assert.Equal(t, map[string][]byte{tt.downloadURL: []byte(tt.content)}, files)
		})
	}
}
