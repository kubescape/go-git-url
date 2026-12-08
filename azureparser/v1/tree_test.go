package v1

import (
	"testing"

	"github.com/kubescape/go-git-url/apis/azureapi"
	"github.com/stretchr/testify/assert"
)

func TestListAllNames(t *testing.T) {
	{
		az, err := NewAzureParserWithURL(urlA)
		assert.NoError(t, err)
		tree, err := az.ListAllNames()
		assert.NoError(t, err)
		assert.Equal(t, 1440, len(tree))
	}
}

func TestGetFileExtension(t *testing.T) {
	assert.Equal(t, "yaml", getFileExtension("my/name.yaml"))
	assert.Equal(t, "txt", getFileExtension("/my/name.txt"))
	assert.Equal(t, "json", getFileExtension("myName.json"))
	assert.Equal(t, "", getFileExtension("myName"))
}

type siblingDirsAPI struct{ azureapi.AzureAPI }

func (*siblingDirsAPI) GetRepoTree(owner, project, repo, branch string, headers *azureapi.Headers) (*azureapi.Tree, error) {
	tree := &azureapi.Tree{}
	for _, path := range []string{"/k8s/deploy.yaml", "/k8s/sub/svc.yaml", "/k8s-old/deploy.yaml", "/k8sx.yaml"} {
		tree.InnerTree = append(tree.InnerTree, azureapi.InnerTree{Path: path, GitObjectType: azureapi.ObjectTypeFile})
	}
	return tree, nil
}

func TestListFilesNamesWithExtensionSiblingDirs(t *testing.T) {
	for _, path := range []string{"/k8s", "/k8s/"} {
		az := &AzureURL{azureAPI: &siblingDirsAPI{}, host: "dev.azure.com", owner: "o", project: "p", repo: "r", branch: "main", path: path}
		files, err := az.ListFilesNamesWithExtension([]string{"yaml"})
		assert.NoError(t, err)
		assert.Equal(t, []string{"/k8s/deploy.yaml", "/k8s/sub/svc.yaml"}, files, "path %q", path)
	}
}
