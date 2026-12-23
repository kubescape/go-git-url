package azureapi

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionTypeOfCommit(t *testing.T) {
	const sha = "9300d038ca1be76711aacb2f7ba59b67f4bbddf1"

	assert.Contains(t, APIRepoTree("o", "p", "r", sha), "&versionDescriptor.versionType=commit")
	assert.Contains(t, APILastCommitsOfBranch("o", "p", "r", sha), "&searchCriteria.itemVersion.versionType=commit")

	for _, branch := range []string{"main", "9300d038"} {
		assert.NotContains(t, APIRepoTree("o", "p", "r", branch), "versionType")
		assert.NotContains(t, APILastCommitsOfBranch("o", "p", "r", branch), "versionType")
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
