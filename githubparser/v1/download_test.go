package v1

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kubescape/go-git-url/apis/githubapi"
	"github.com/stretchr/testify/assert"
)

const goodToken = "good"

// tokenHost serves api.github.com and raw.githubusercontent.com for two
// repositories, o/private and o/public. Like GitHub, it answers 404 to a request
// that may not see the file, and to any token it does not accept.
type tokenHost struct{ requests []*http.Request }

func (h *tokenHost) RoundTrip(req *http.Request) (*http.Response, error) {
	h.requests = append(h.requests, req)

	auth := req.Header.Get("Authorization")
	allowed := auth == "token "+goodToken || (auth == "" && strings.Contains(req.URL.Path, "/public/"))

	resp := &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Header: http.Header{}, Request: req}
	body := "404: Not Found"
	if allowed {
		resp.StatusCode, resp.Status = http.StatusOK, "200 OK"
		body = "kind: Pod"
		if req.URL.Host == "api."+githubapi.DEFAULT_HOST {
			body = `{"tree":[{"path":"a.yaml","type":"blob"},{"path":"docs/b.md","type":"blob"}]}`
		}
	}
	resp.Body = io.NopCloser(strings.NewReader(body))
	return resp, nil
}

func useTokenHost(t *testing.T) *tokenHost {
	host := &tokenHost{}
	defaultTransport := http.DefaultTransport
	http.DefaultTransport = host
	t.Cleanup(func() { http.DefaultTransport = defaultTransport })
	return host
}

func TestDownloadPrivateRepoWithToken(t *testing.T) {
	const raw = "https://raw.githubusercontent.com/o/private/main/"

	tests := []struct {
		name     string
		url      string
		download func(gh *GitHubURL) (map[string][]byte, map[string]error)
		want     []string
	}{
		{"all files", "https://github.com/o/private/tree/main", (*GitHubURL).DownloadAllFiles, []string{raw + "a.yaml", raw + "docs/b.md"}},
		{"by extension", "https://github.com/o/private/tree/main", func(gh *GitHubURL) (map[string][]byte, map[string]error) {
			return gh.DownloadFilesWithExtension([]string{"yaml"})
		}, []string{raw + "a.yaml"}},
		{"file link", "https://github.com/o/private/blob/main/a.yaml", (*GitHubURL).DownloadAllFiles, []string{raw + "a.yaml"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTokenHost(t)
			gh, err := NewGitHubParserWithURL(tt.url)
			assert.NoError(t, err)
			gh.SetToken(goodToken)

			files, errs := tt.download(gh)

			assert.Empty(t, errs)
			var got []string
			for url, content := range files {
				got = append(got, url)
				assert.Equal(t, "kind: Pod", string(content))
			}
			assert.ElementsMatch(t, tt.want, got)
		})
	}
}

func TestDownloadPublicFile(t *testing.T) {
	// A file link needs no API call, so it works without a token and must keep
	// working with one that has expired.
	for _, token := range []string{"", goodToken, "expired"} {
		t.Run("token "+token, func(t *testing.T) {
			useTokenHost(t)
			gh, err := NewGitHubParserWithURL("https://github.com/o/public/blob/main/a.yaml")
			assert.NoError(t, err)
			gh.SetToken(token)

			files, errs := gh.DownloadAllFiles()

			assert.Empty(t, errs)
			assert.Len(t, files, 1)
		})
	}
}

func TestDownloadPrivateFileRefused(t *testing.T) {
	for token, requests := range map[string]int{"": 1, "expired": 2} {
		t.Run("token "+token, func(t *testing.T) {
			host := useTokenHost(t)
			gh, err := NewGitHubParserWithURL("https://github.com/o/private/blob/main/a.yaml")
			assert.NoError(t, err)
			gh.SetToken(token)

			files, errs := gh.DownloadAllFiles()

			assert.Empty(t, files)
			assert.Len(t, errs, 1)
			assert.Len(t, host.requests, requests)
		})
	}
}
