package githubapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The builders are exported and take values that are already escaped, so they
// must not escape them again.
func TestURLBuildersKeepEscapedInput(t *testing.T) {
	assert.Equal(t, "https://raw.githubusercontent.com/o/r/fix-%2312/docs/a%23b.yaml", APIRaw("o", "r", "fix-%2312", "docs/a%23b.yaml"))
	assert.Equal(t, "https://api.github.com/repos/o/r/git/trees/fix-%2312?recursive=1", APIRepoTree("o", "r", "fix-%2312"))
	assert.Equal(t, "https://api.github.com/repos/o/r/commits/fix-%2312", APILastCommitsOfBranch("o", "r", "fix-%2312"))
	assert.Equal(t, "https://api.github.com/repos/o/r/commits/main?path=a%26b.yaml", APILastCommitsOfPath("o", "r", "main", "a%26b.yaml"))
}
