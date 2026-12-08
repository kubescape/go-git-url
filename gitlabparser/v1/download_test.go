package v1

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathsToURLs(t *testing.T) {
	gl := &GitLabURL{host: "gitlab.com", owner: "group/sub", repo: "repo", branch: "feature/x"}

	urls := gl.pathsToURLs([]string{"README.md", "docs/guide/README.md"})

	assert.Equal(t, []string{
		"https://gitlab.com/api/v4/projects/group%2Fsub%2Frepo/repository/files/README.md/raw?ref=feature%2Fx",
		"https://gitlab.com/api/v4/projects/group%2Fsub%2Frepo/repository/files/docs%2Fguide%2FREADME.md/raw?ref=feature%2Fx",
	}, urls)
}

type captureTransport struct{ requests []*http.Request }

func (c *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.requests = append(c.requests, req)
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader("kind: Pod")),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func TestDownloadAllFilesOfFileURL(t *testing.T) {
	transport := &captureTransport{}
	defaultTransport := http.DefaultTransport
	http.DefaultTransport = transport
	defer func() { http.DefaultTransport = defaultTransport }()

	gl, err := NewGitLabParserWithURL("", "https://gitlab.com/group/repo/-/blob/dev/docs/pod.yaml")
	assert.NoError(t, err)
	gl.SetToken("secret")

	files, errs := gl.DownloadAllFiles()

	assert.Empty(t, errs)
	assert.Len(t, files, 1)
	assert.Len(t, transport.requests, 1)
	req := transport.requests[0]
	assert.Equal(t, "/api/v4/projects/group%2Frepo/repository/files/docs%2Fpod.yaml/raw", req.URL.EscapedPath())
	assert.Equal(t, "dev", req.URL.Query().Get("ref"))
	assert.Equal(t, "Bearer secret", req.Header.Get("Authorization"))
}

type treeTransport struct{}

func (treeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `[{"path":"docs/a.yaml","type":"blob"},{"path":"docs/b.yaml","type":"blob"}]`
	if strings.HasSuffix(req.URL.Path, "/repository/commits") {
		body = `[{"id":"e7d287e491b4002bc59d67ad7423d8119fc89e6c"}]`
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func TestParseReuseClearsFileState(t *testing.T) {
	defaultTransport := http.DefaultTransport
	http.DefaultTransport = treeTransport{}
	defer func() { http.DefaultTransport = defaultTransport }()

	gl, err := NewGitLabParserWithURL("", "https://gitlab.com/group/repo/-/blob/main/docs/pod.yaml")
	assert.NoError(t, err)

	assert.NoError(t, gl.Parse("https://gitlab.com/group/repo/-/tree/main/docs"))
	assert.False(t, gl.isFile)
	assert.Equal(t, "main", gl.GetBranchName())
	assert.Equal(t, "docs", gl.GetPath())
	files, err := gl.ListFilesNames()
	assert.NoError(t, err)
	assert.Equal(t, []string{"docs/a.yaml", "docs/b.yaml"}, files)

	assert.NoError(t, gl.Parse("https://gitlab.com/group/repo/-/blob/main/docs/pod.yaml"))
	assert.NoError(t, gl.Parse("https://gitlab.com/group/repo"))
	assert.False(t, gl.isFile)
	assert.Equal(t, "", gl.GetBranchName())
	assert.Equal(t, "", gl.GetPath())
}
