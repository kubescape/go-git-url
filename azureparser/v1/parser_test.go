package v1

import (
	"io"
	"net/http"
	"path"
	"strings"
	"testing"

	"github.com/kubescape/go-git-url/apis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	urlA = "https://dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public"
	urlB = "https://dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public?path=/rules-tests/alert-rw-hostpath/deployment/expected.json"
	urlC = "https://dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public?path=/scripts&version=GBdev&_a=contents"
	urlD = "https://dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public?path=/scripts&version=GTv1.0.1&_a=contents"
	urlE = "https://dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public?path=%2F&version=GBdev"
	urlF = "https://dwertent@dev.azure.com/dwertent/ks-testing-public/_git/ks-testing-public"
	// scp-like syntax supported by git for ssh
	// see: https://mirrors.edge.kernel.org/pub/software/scm/git/docs/git-clone.html#URLS
	// regular form
	urlG = "git@ssh.dev.azure.com:v3/dwertent/ks-testing-public/ks-testing-public"
)

func TestNewAzureParserWithURL(t *testing.T) {
	{
		az, err := NewAzureParserWithURL(urlA)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "", az.GetBranchName())
		assert.Equal(t, "", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlB)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "", az.GetBranchName())
		assert.Equal(t, "/rules-tests/alert-rw-hostpath/deployment/expected.json", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlC)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "dev", az.GetBranchName())
		assert.Equal(t, "", az.GetTag())
		assert.Equal(t, "/scripts", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlD)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "v1.0.1", az.GetTag())
		assert.Equal(t, "", az.GetBranchName())
		assert.Equal(t, "/scripts", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlE)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "", az.GetTag())
		assert.Equal(t, "dev", az.GetBranchName())
		assert.Equal(t, "/", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlF)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "", az.GetBranchName())
		assert.Equal(t, "", az.GetPath())
	}
	{
		az, err := NewAzureParserWithURL(urlG)
		assert.NoError(t, err)
		assert.NoError(t, err)
		assert.Equal(t, "dev.azure.com", az.GetHostName())
		assert.Equal(t, "azure", az.GetProvider())
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, "", az.GetBranchName())
		assert.Equal(t, "", az.GetPath())
	}
}

func TestNewAzureParserWithoutProject(t *testing.T) {
	for _, shortURL := range []string{
		"https://dev.azure.com/dwertent/_git/ks-testing-public",
		"https://dwertent@dev.azure.com/dwertent/_git/ks-testing-public",
		"https://dev.azure.com/dwertent/_git/ks-testing-public?path=/scripts&version=GBdev",
	} {
		az, err := NewAzureParserWithURL(shortURL)
		assert.NoError(t, err)
		assert.Equal(t, "dwertent", az.GetOwnerName())
		assert.Equal(t, "ks-testing-public", az.GetProjectName())
		assert.Equal(t, "ks-testing-public", az.GetRepoName())
		assert.Equal(t, urlA, az.GetURL().String())
		assert.Equal(t, urlA, az.GetHttpCloneURL())
	}

	az, err := NewAzureParserWithURL("https://dev.azure.com/dwertent/_git/ks-testing-public?path=/scripts&version=GBdev")
	assert.NoError(t, err)
	assert.Equal(t, "dev", az.GetBranchName())
	assert.Equal(t, "/scripts", az.GetPath())

	_, err = NewAzureParserWithURL("https://dev.azure.com/dwertent/_git")
	assert.Error(t, err)
}

func TestAzureExplicitURLPrecedesOverlappingShorthand(t *testing.T) {
	for _, tt := range []struct {
		name, input, project, repo, branch, tag, filePath, canonical string
	}{
		{
			name:    "overlapping explicit form",
			input:   "https://dev.azure.com/org/_git/_git/repo?path=%2Fsome%2Ffile&version=GBfeature%2Fone",
			project: "_git", repo: "repo", branch: "feature/one", filePath: "/some/file",
			canonical: "https://dev.azure.com/org/_git/_git/repo",
		},
		{
			name:    "explicit with extra path",
			input:   "https://dev.azure.com/org/project/_git/repo/extra?version=GTv1",
			project: "project", repo: "repo", tag: "v1",
			canonical: "https://dev.azure.com/org/project/_git/repo",
		},
		{
			name:    "shorthand with query",
			input:   "https://dev.azure.com/org/_git/repo?path=%2Fdir&version=GBdev",
			project: "repo", repo: "repo", branch: "dev", filePath: "/dir",
			canonical: "https://dev.azure.com/org/repo/_git/repo",
		},
		{
			name:    "shorthand with extra path",
			input:   "https://dev.azure.com/org/_git/repo/extra",
			project: "repo", repo: "repo",
			canonical: "https://dev.azure.com/org/repo/_git/repo",
		},
		{
			name:    "three-segment shorthand remains valid",
			input:   "https://dev.azure.com/org/_git/_git",
			project: "_git", repo: "_git",
			canonical: "https://dev.azure.com/org/_git/_git/_git",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			az, err := NewAzureParserWithURL(tt.input)
			require.NoError(t, err)
			assert.Equal(t, "org", az.GetOwnerName())
			assert.Equal(t, tt.project, az.GetProjectName())
			assert.Equal(t, tt.repo, az.GetRepoName())
			assert.Equal(t, tt.branch, az.GetBranchName())
			assert.Equal(t, tt.tag, az.GetTag())
			assert.Equal(t, tt.filePath, az.GetPath())
			assert.Equal(t, tt.canonical, az.GetHttpCloneURL())
		})
	}
}

func TestAzureURLWithSpaces(t *testing.T) {
	for in, want := range map[string]string{
		"https://dev.azure.com/dwertent/_git/My%20Project":          "https://dev.azure.com/dwertent/My%20Project/_git/My%20Project",
		"https://dev.azure.com/dwertent/My%20Project/_git/repo":     "https://dev.azure.com/dwertent/My%20Project/_git/repo",
		"ssh://git@ssh.dev.azure.com/v3/dwertent/My%20Project/repo": "https://dev.azure.com/dwertent/My%20Project/_git/repo",
	} {
		az, err := NewAzureParserWithURL(in)
		require.NoError(t, err, in)
		assert.Equal(t, "My Project", az.GetProjectName(), in)
		assert.Equal(t, want, az.GetURL().String(), in)
		assert.Equal(t, want, az.GetHttpCloneURL(), in)
	}
}

func TestNewAzureParserWithCommitURL(t *testing.T) {
	const sha = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"
	composer, err := apis.NewUrlComposer(apis.ProviderAzure, urlA, "/scripts")
	require.NoError(t, err)

	az, err := NewAzureParserWithURL(composer.FileUrlByCommit(sha))
	require.NoError(t, err)
	assert.Equal(t, sha, az.GetBranchName())
	assert.Equal(t, "", az.GetTag())
	assert.Equal(t, "/scripts", az.GetPath())
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAzureOverlappingExplicitURLUsesItsRepositoryInAPI(t *testing.T) {
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	var gotPath string
	http.DefaultTransport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotPath = r.URL.Path
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"value":[]}`)), Request: r}, nil
	})
	az, err := NewAzureParserWithURL("https://dev.azure.com/org/_git/_git/repo?version=GBdev")
	require.NoError(t, err)
	_, err = az.GetTree()
	require.NoError(t, err)
	assert.Equal(t, "/org/_git/_apis/git/repositories/repo/items", gotPath)
}

// The kind of the revision in the link must reach the Azure API: a branch can have
// a name of 40 hexadecimal characters too.
func TestRevisionKindReachesTheAPI(t *testing.T) {
	const hex40 = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"

	var requests []string
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		request := path.Base(r.URL.Path)
		for _, key := range []string{"versionDescriptor.", "searchCriteria.itemVersion."} {
			if q.Has(key + "version") {
				request += " version=" + q.Get(key+"version") + " type=" + q.Get(key+"versionType")
			}
		}
		requests = append(requests, request)
		body := `{"value": [{"name": "main", "isBaseVersion": true}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})

	for _, tt := range []struct {
		name, query string
		want        []string
	}{
		{"commit", "?version=GC" + hex40, []string{"items version=" + hex40 + " type=commit", "commits version=" + hex40 + " type=commit"}},
		{"branch", "?version=GB" + hex40, []string{"items version=" + hex40 + " type=", "commits version=" + hex40 + " type="}},
		{"no revision", "", []string{"branches", "items version=main type=", "commits version=main type="}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requests = nil
			az, err := NewAzureParserWithURL(urlA + tt.query)
			require.NoError(t, err)

			_, err = az.GetTree()
			require.NoError(t, err)
			_, err = az.GetLatestCommit()
			require.NoError(t, err)
			assert.Equal(t, tt.want, requests)
		})
	}

	t.Run("branch set after a commit link", func(t *testing.T) {
		requests = nil
		az, err := NewAzureParserWithURL(urlA + "?version=GC" + hex40)
		require.NoError(t, err)
		az.SetBranchName(hex40)

		_, err = az.GetTree()
		require.NoError(t, err)
		assert.Equal(t, []string{"items version=" + hex40 + " type="}, requests)
	})

	t.Run("invalid reparse keeps both requests pinned", func(t *testing.T) {
		requests = nil
		az, err := NewAzureParserWithURL(urlA + "?version=GC" + hex40)
		require.NoError(t, err)
		require.Error(t, az.Parse(urlA+"?version=GC"))
		_, err = az.GetTree()
		require.NoError(t, err)
		_, err = az.GetLatestCommit()
		require.NoError(t, err)
		assert.Equal(t, []string{"items version=" + hex40 + " type=commit", "commits version=" + hex40 + " type=commit"}, requests)
	})
}

func TestInvalidVersionDoesNotFallBackToDefaultBranch(t *testing.T) {
	const sha = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"
	for _, version := range []string{"", "GC", "GC1234", "GC" + sha + "0", "GC" + sha[:39] + "z", "GC%zz", "GBmain&version=GC" + sha} {
		t.Run(version, func(t *testing.T) {
			_, err := NewAzureParserWithURL(urlA + "?version=" + version)
			require.Error(t, err)
		})
	}
}

func TestCommitDownloadsUseTheTreeRevision(t *testing.T) {
	const sha = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"
	const file = "/dir/a & b.yaml"
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		_, token, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "test-token", token)
		if q.Has("commitOrBranch") {
			assert.Equal(t, sha, q.Get("commitOrBranch"))
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("branch contents")), Request: r}, nil
		}
		assert.Equal(t, "/dwertent/ks-testing-public/_apis/git/repositories/ks-testing-public/items", r.URL.Path)
		assert.Equal(t, sha, q.Get("versionDescriptor.version"))
		body := `{"value":[{"gitObjectType":"blob","path":"` + file + `"}]}`
		if q.Has("path") {
			assert.Equal(t, "commit", q.Get("versionDescriptor.versionType"))
			assert.Equal(t, file, q.Get("path"))
			assert.Equal(t, "true", q.Get("download"))
			body = "pinned contents"
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})

	az, err := NewAzureParserWithURL(urlA + "?version=GC" + sha)
	require.NoError(t, err)
	az.SetToken("test-token")
	check := func(files map[string][]byte, errs map[string]error) {
		t.Helper()
		require.Empty(t, errs)
		require.Len(t, files, 1)
		for _, data := range files {
			assert.Equal(t, "pinned contents", string(data))
		}
	}
	check(az.DownloadAllFiles())
	check(az.DownloadFilesWithExtension([]string{"yaml"}))

	require.NoError(t, az.Parse(urlA+"?version=GB"+sha))
	files, errs := az.DownloadAllFiles()
	require.Empty(t, errs)
	require.Len(t, files, 1)
	for _, data := range files {
		assert.Equal(t, "branch contents", string(data))
	}
}

func TestParseForgetsThePreviousURL(t *testing.T) {
	const sha = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"
	for _, version := range []string{"GC" + sha, "GBdev", "GTv1.0.1"} {
		az, err := NewAzureParserWithURL(urlA + "?path=/scripts&version=" + version)
		require.NoError(t, err)

		require.NoError(t, az.Parse(urlA))
		assert.Empty(t, az.GetBranchName(), version)
		assert.Empty(t, az.GetTag(), version)
		assert.Empty(t, az.GetPath(), version)
	}
}

func TestSetDefaultBranch(t *testing.T) {
	{
		az, err := NewAzureParserWithURL(urlA)
		assert.NoError(t, err)
		assert.NoError(t, az.SetDefaultBranchName())
		assert.Equal(t, "master", az.GetBranchName())
	}
	{
		az, err := NewAzureParserWithURL(urlE)
		assert.NoError(t, err)
		assert.NoError(t, az.SetDefaultBranchName())
		assert.Equal(t, "master", az.GetBranchName())
	}
	{
		az, err := NewAzureParserWithURL(urlF)
		assert.NoError(t, err)
		assert.NoError(t, az.SetDefaultBranchName())
		assert.Equal(t, "master", az.GetBranchName())
	}
}
