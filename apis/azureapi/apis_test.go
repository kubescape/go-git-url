package azureapi

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The exported builders take a branch. Its name can look like a commit SHA.
func TestBranchBuildersNeverAskForACommit(t *testing.T) {
	for _, branch := range []string{"main", "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"} {
		assert.NotContains(t, APIRepoTree("o", "p", "r", branch), "versionType")
		assert.NotContains(t, APILastCommitsOfBranch("o", "p", "r", branch), "versionType")
		assert.NotContains(t, APILastCommitsOfPath("o", "p", "r", branch, "/a.yaml"), "versionType")
	}
}

func TestQueryValuesAreEscaped(t *testing.T) {
	const branch, path = "feature/a&b#c", "/dir/a&b c.yaml"

	for name, link := range map[string]string{
		"versionDescriptor.version":          APIRepoTree("o", "p", "r", branch),
		"searchCriteria.itemVersion.version": APILastCommitsOfBranch("o", "p", "r", branch),
		"commitOrBranch":                     APIRaw("o", "p", "r", branch, path),
	} {
		u, err := url.Parse(link)
		require.NoError(t, err)
		assert.Equal(t, branch, u.Query().Get(name), link)
	}

	u, err := url.Parse(APIRaw("o", "p", "r", branch, path))
	require.NoError(t, err)
	assert.Equal(t, path, u.Query().Get("path"))
	u, err = url.Parse(APILastCommitsOfPath("o", "p", "r", branch, path))
	require.NoError(t, err)
	assert.Equal(t, path, u.Query().Get("searchCriteria.itemPath"))
}

func TestRedirectComparesEffectivePorts(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		allowed  bool
	}{
		{"https://dev.azure.com:08443", "https://DEV.azure.com:8443", true},
		{"https://dev.azure.com:00443", "https://dev.azure.com", true},
		{"https://dev.azure.com:08443", "https://dev.azure.com:8444", false},
		{"https://dev.azure.com:08443", "http://dev.azure.com:8443", false},
		{"https://dev.azure.com", "https://other.azure.com:443", false},
		{"https://dev.azure.com:000", "https://dev.azure.com", false},
	} {
		t.Run(tc.from+" to "+tc.to, func(t *testing.T) {
			from, err := http.NewRequest(http.MethodGet, tc.from, nil)
			require.NoError(t, err)
			to, err := http.NewRequest(http.MethodGet, tc.to, nil)
			require.NoError(t, err)
			err = checkRedirect(to, []*http.Request{from})
			if tc.allowed {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestAzureClientHasTimeout(t *testing.T) {
	require.True(t, NewAzureAPI().httpClient.Timeout > 0, "Azure requests need a finite timeout")
}
