package gitlabapi

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubRoundTripper struct {
	body string
}

func (s *stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func gitLabAPIReturning(body string) *GitLabAPI {
	gl := NewGitLabAPI("gitlab.com")
	gl.httpClient = &http.Client{Transport: &stubRoundTripper{body: body}}
	return gl
}

func TestGetLatestCommitEmptyList(t *testing.T) {
	// GitLab answers 200 with an empty array for a project that has no commits
	commit, err := gitLabAPIReturning(`[]`).GetLatestCommit("kubescape", "go-git-url", "master", &Headers{})

	assert.Error(t, err)
	assert.Nil(t, commit)
}

func TestGetLatestCommitNotAList(t *testing.T) {
	// anything that is not a JSON array leaves data nil
	commit, err := gitLabAPIReturning(`{"message":"401 Unauthorized"}`).GetLatestCommit("kubescape", "go-git-url", "master", &Headers{})

	assert.Error(t, err)
	assert.Nil(t, commit)
}

func TestGetLatestCommit(t *testing.T) {
	body := `[{"id":"e7d287e491b4002bc59d67ad7423d8119fc89e6c","short_id":"e7d287e4","title":"updated interface","author_name":"David Wertenteil"}]`

	commit, err := gitLabAPIReturning(body).GetLatestCommit("kubescape", "go-git-url", "master", &Headers{})

	assert.NoError(t, err)
	assert.NotNil(t, commit)
	assert.Equal(t, "e7d287e491b4002bc59d67ad7423d8119fc89e6c", commit.ID)
	assert.Equal(t, "updated interface", commit.Title)
}

type routeRoundTripper struct {
	handler func(req *http.Request) string
	urls    []string
}

func (r *routeRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	r.urls = append(r.urls, req.URL.String())
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(r.handler(req))),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func gitLabAPIRouting(handler func(req *http.Request) string) (*GitLabAPI, *routeRoundTripper) {
	rt := &routeRoundTripper{handler: handler}
	gl := NewGitLabAPI("gitlab.com")
	gl.httpClient = &http.Client{Transport: rt}
	return gl, rt
}

func TestGetDefaultBranchNameBeyondFirstBranchPage(t *testing.T) {
	// GitLab lists 20 branches per page, so the default one is often not on the first page
	gl, _ := gitLabAPIRouting(func(req *http.Request) string {
		if strings.HasSuffix(req.URL.EscapedPath(), "/repository/branches") {
			return `[{"name":"a-feature","default":false},{"name":"b-feature","default":false}]`
		}
		return `{"id":1,"default_branch":"trunk"}`
	})

	branch, err := gl.GetDefaultBranchName("group", "repo", &Headers{})

	assert.NoError(t, err)
	assert.Equal(t, "trunk", branch)
}

func TestGetDefaultBranchNameEmptyProject(t *testing.T) {
	gl, _ := gitLabAPIRouting(func(req *http.Request) string { return `{"id":1,"default_branch":null}` })

	branch, err := gl.GetDefaultBranchName("group", "repo", &Headers{})

	assert.Error(t, err)
	assert.Empty(t, branch)
}

func TestGetRepoTreeFollowsPages(t *testing.T) {
	page := func(prefix string, n int) string {
		entries := make([]string, n)
		for i := range entries {
			entries[i] = fmt.Sprintf(`{"name":"f%d","type":"blob","path":"%s/f%d"}`, i, prefix, i)
		}
		return "[" + strings.Join(entries, ",") + "]"
	}
	gl, rt := gitLabAPIRouting(func(req *http.Request) string {
		if req.URL.Query().Get("page") == "2" {
			return page("docs", 1)
		}
		return page("src", 100)
	})

	tree, err := gl.GetRepoTree("group", "repo", "main", &Headers{})

	assert.NoError(t, err)
	assert.Len(t, *tree, 101)
	assert.Equal(t, "docs/f0", (*tree)[100].Path)
	for _, u := range rt.urls {
		assert.Contains(t, u, "recursive=true")
		assert.Contains(t, u, "ref=main")
	}
}
