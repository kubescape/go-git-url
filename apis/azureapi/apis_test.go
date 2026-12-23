package azureapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
