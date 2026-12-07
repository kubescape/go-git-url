package v1

import (
	"testing"

	"github.com/kubescape/go-git-url/apis/gitlabapi"
	"github.com/stretchr/testify/assert"
)

type siblingDirsAPI struct{ gitlabapi.GitLabAPI }

func (*siblingDirsAPI) GetRepoTree(owner, repo, branch string, headers *gitlabapi.Headers) (*gitlabapi.Tree, error) {
	tree := gitlabapi.Tree{}
	for _, path := range []string{"k8s/deploy.yaml", "k8s/sub/svc.yaml", "k8s-old/deploy.yaml", "k8sx.yaml"} {
		tree = append(tree, gitlabapi.InnerTree{Path: path, Type: gitlabapi.ObjectTypeFile})
	}
	return &tree, nil
}

func TestListFilesNamesWithExtensionSiblingDirs(t *testing.T) {
	for _, path := range []string{"k8s", "k8s/"} {
		gl := &GitLabURL{gitLabAPI: &siblingDirsAPI{}, host: "gitlab.com", owner: "o", repo: "r", branch: "main", path: path}
		files, err := gl.ListFilesNamesWithExtension([]string{"yaml"})
		assert.NoError(t, err)
		assert.Equal(t, []string{"k8s/deploy.yaml", "k8s/sub/svc.yaml"}, files, "path %q", path)
	}
}
