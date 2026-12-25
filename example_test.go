package giturl_test

import (
	"fmt"

	giturl "github.com/kubescape/go-git-url"
)

func ExampleIGitURL_explicitTag() {
	explicitTag := func(repo giturl.IGitURL) string {
		if tagged, ok := repo.(interface{ GetTag() string }); ok {
			return tagged.GetTag()
		}
		return ""
	}

	for _, raw := range []string{
		"https://github.com/o/r/tree/refs/tags/v1",
		"https://github.com/o/r/tree/refs/heads/v1",
		"https://github.com/o/r",
		"https://dev.azure.com/o/p/_git/r?version=GTv1",
	} {
		repo, err := giturl.NewGitURL(raw)
		if err != nil {
			panic(err)
		}
		fmt.Printf("branch=%q tag=%q\n", repo.GetBranchName(), explicitTag(repo))
	}
	// Output:
	// branch="" tag="v1"
	// branch="v1" tag=""
	// branch="" tag=""
	// branch="" tag="v1"
}
