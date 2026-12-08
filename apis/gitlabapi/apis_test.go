package gitlabapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestGetRepoTreeKeepsSnapshotAcrossPages(t *testing.T) {
	const branch = "feature/a+b"
	const commit = "e7d287e491b4002bc59d67ad7423d8119fc89e6c"
	var original Tree
	for i := 0; i <= treePageSize; i++ {
		original = append(original, InnerTree{Path: fmt.Sprintf("file-%03d", i), Type: ObjectTypeFile})
	}
	head := original
	gl, rt := gitLabAPIRouting(func(req *http.Request) string {
		query := req.URL.Query()
		assert.Equal(t, "Bearer token", req.Header.Get("Authorization"))
		switch req.URL.Path {
		case "/api/v4/projects/group/repo/repository/commits":
			assert.Equal(t, branch, query.Get("ref_name"))
			return `[{"id":"` + commit + `"}]`
		case "/api/v4/projects/group/repo/repository/tree":
			assert.Equal(t, "true", query.Get("recursive"))
			assert.Equal(t, commit, query.Get("ref"))
			snapshot := head
			if query.Get("ref") == commit {
				snapshot = original
			}
			var page Tree
			switch query.Get("page") {
			case "1":
				page = snapshot[:treePageSize]
				// A new path sorts ahead of all previously listed entries.
				head = append(Tree{{Path: "added"}}, original...)
			case "2":
				page = snapshot[treePageSize:]
			default:
				t.Fatalf("unexpected page: %s", req.URL)
			}
			data, err := json.Marshal(page)
			require.NoError(t, err)
			return string(data)
		default:
			t.Fatalf("unexpected request: %s", req.URL)
			return ""
		}
	})

	tree, err := gl.GetRepoTree("group", "repo", branch, &Headers{Token: "token"})
	require.NoError(t, err)
	assert.Equal(t, original.ListAllFiles(), tree.ListAllFiles())
	assert.Len(t, rt.urls, 3, "one ref lookup and two tree pages")
}

func TestGetRepoTreeRequiresCommitID(t *testing.T) {
	for _, response := range []string{`[]`, `[{}]`} {
		gl, rt := gitLabAPIRouting(func(req *http.Request) string { return response })
		tree, err := gl.GetRepoTree("group", "repo", "main", &Headers{})

		require.Error(t, err)
		assert.Nil(t, tree)
		assert.Len(t, rt.urls, 1, "must stop before requesting an unpinned tree")
	}
}
