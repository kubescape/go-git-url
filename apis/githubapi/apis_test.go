package githubapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestURLsEscapeBranchAndPath(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"tree of a branch with #", APIRepoTree("o", "r", "fix-#12"), "https://api.github.com/repos/o/r/git/trees/fix-%2312?recursive=1"},
		{"tree of a branch with a slash", APIRepoTree("o", "r", "feature/x"), "https://api.github.com/repos/o/r/git/trees/feature/x?recursive=1"},
		{"commit of a branch with #", APILastCommitsOfBranch("o", "r", "fix-#12"), "https://api.github.com/repos/o/r/commits/fix-%2312"},
		{"commit of a branch with %", APILastCommitsOfBranch("o", "r", "50%"), "https://api.github.com/repos/o/r/commits/50%25"},
		{"commits of a path with &", APILastCommitsOfPath("o", "r", "main", "a&b.yaml"), "https://api.github.com/repos/o/r/commits/main?path=a%26b.yaml"},
		{"raw file with #", APIRaw("o", "r", "main", "dir/a#b.yaml"), "https://raw.githubusercontent.com/o/r/main/dir/a%23b.yaml"},
		{"raw file with ?", APIRaw("o", "r", "main", "a?b.yaml"), "https://raw.githubusercontent.com/o/r/main/a%3Fb.yaml"},
		{"raw file of a full ref", APIRaw("o", "r", "refs/heads/fix-#12", "a.yaml"), "https://raw.githubusercontent.com/o/r/refs/heads/fix-%2312/a.yaml"},
		{"raw file with nothing to escape", APIRaw("o", "r", "main", "dir/a.yaml"), "https://raw.githubusercontent.com/o/r/main/dir/a.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
