package bitbucketapi

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubRoundTripper struct {
	body       string
	requestURL string
}

func (s *stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s.requestURL = req.URL.String()
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func bitBucketAPIReturning(body string) *BitBucketAPI {
	api := NewBitBucketAPI()
	api.httpClient = &http.Client{Transport: &stubRoundTripper{body: body}}
	return api
}

type endpointAwareRoundTripper struct {
	requestedURLs []string
}

func (s *endpointAwareRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s.requestedURLs = append(s.requestedURLs, req.URL.String())

	body := `{"type":"repository"}`
	switch req.URL.Path {
	case "/!api/2.0/repositories/atlassian/atlaskit-mk-2":
		body = `{"mainbranch":{"name":"master","type":"branch"},"type":"repository"}`
	case "/!api/2.0/repositories/atlassian/atlaskit-mk-2/branching-model":
		body = `{"development":{"name":"develop"},"type":"branchingmodel"}`
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func TestGetLatestCommitNoValues(t *testing.T) {
	// a paged endpoint answers with an empty values array rather than an error
	commit, err := bitBucketAPIReturning(`{"values":[],"pagelen":10}`).GetLatestCommit("matthyx", "ks-testing-public", "main", &Headers{})

	assert.Error(t, err)
	assert.Nil(t, commit)
}

func TestGetLatestCommit(t *testing.T) {
	body := `{"values":[{"type":"commit","hash":"a1b2c3d4","message":"initial commit"}],"pagelen":10}`

	commit, err := bitBucketAPIReturning(body).GetLatestCommit("matthyx", "ks-testing-public", "main", &Headers{})

	assert.NoError(t, err)
	assert.NotNil(t, commit)
	assert.Equal(t, "a1b2c3d4", commit.Hash)
	assert.Equal(t, "initial commit", commit.Message)
}

func TestGetLatestCommitEncodesBranchName(t *testing.T) {
	const branch = "release#2025&hotfix"
	transport := &stubRoundTripper{body: `{"values":[{"hash":"a1b2c3d4"}]}`}
	api := NewBitBucketAPI()
	api.httpClient = &http.Client{Transport: transport}

	_, _ = api.GetLatestCommit("matthyx", "ks-testing-public", branch, &Headers{})

	requested, err := url.Parse(transport.requestURL)
	assert.NoError(t, err)
	assert.Equal(t, branch, requested.Query().Get("include"))
}

func TestGetDefaultBranchName(t *testing.T) {
	body := `{"mainbranch":{"name":"master","type":"branch"},"type":"repository"}`

	branch, err := bitBucketAPIReturning(body).GetDefaultBranchName("atlassian", "atlaskit-mk-2", &Headers{})

	assert.NoError(t, err)
	assert.Equal(t, "master", branch)
}

func TestGetDefaultBranchNameMissingMainBranch(t *testing.T) {
	branch, err := bitBucketAPIReturning(`{"type":"repository"}`).GetDefaultBranchName("atlassian", "atlaskit-mk-2", &Headers{})

	assert.Error(t, err)
	assert.Empty(t, branch)
}

func TestGetDefaultBranchNameUsesRepositoryEndpoint(t *testing.T) {
	transport := &endpointAwareRoundTripper{}
	api := NewBitBucketAPI()
	api.httpClient = &http.Client{Transport: transport}

	branch, err := api.GetDefaultBranchName("atlassian", "atlaskit-mk-2", &Headers{})

	assert.NoError(t, err)
	assert.Equal(t, "master", branch)
	assert.Equal(t, []string{APIRepo("atlassian", "atlaskit-mk-2")}, transport.requestedURLs)
}
