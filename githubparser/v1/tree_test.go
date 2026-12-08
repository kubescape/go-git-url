package v1

import (
	"os"
	"testing"

	"github.com/kubescape/go-git-url/apis/githubapi"
	"github.com/stretchr/testify/assert"
)

func NewGitHubParserWithURLMock(fullURL string) (*GitHubURL, error) {
	gh := NewGitHubParserMock()

	if err := gh.Parse(fullURL); err != nil {
		return gh, err
	}

	return gh, nil
}

func NewGitHubParserMock() *GitHubURL {

	return &GitHubURL{
		gitHubAPI: githubapi.NewMockGitHubAPI(),
		host:      githubapi.DEFAULT_HOST,
		token:     os.Getenv("GITHUB_TOKEN"),
	}
}
func TestListAllNames(t *testing.T) {
	{
		gh, err := NewGitHubParserWithURLMock(urlA)
		assert.NoError(t, err)
		tree, err := gh.ListAllNames()
		assert.NoError(t, err)
		assert.Equal(t, 25, len(tree))
	}
}

func TestGetFileExtension(t *testing.T) {
	assert.Equal(t, "yaml", getFileExtension("my/name.yaml"))
	assert.Equal(t, "txt", getFileExtension("/my/name.txt"))
	assert.Equal(t, "json", getFileExtension("myName.json"))
	assert.Equal(t, "", getFileExtension("myName"))
}

type siblingDirsAPI struct{ githubapi.MockGitHubAPI }

func (*siblingDirsAPI) GetRepoTree(owner, repo, branch string, headers *githubapi.Headers) (*githubapi.Tree, error) {
	tree := &githubapi.Tree{}
	for _, path := range []string{"k8s/deploy.yaml", "k8s/sub/svc.yaml", "k8s-old/deploy.yaml", "k8sx.yaml"} {
		tree.InnerTrees = append(tree.InnerTrees, githubapi.InnerTree{Path: path, Type: githubapi.ObjectTypeFile})
	}
	return tree, nil
}

func TestListFilesNamesWithExtensionSiblingDirs(t *testing.T) {
	for _, path := range []string{"k8s", "k8s/"} {
		gh := &GitHubURL{gitHubAPI: &siblingDirsAPI{}, host: githubapi.DEFAULT_HOST, owner: "o", repo: "r", branch: "main", path: path}
		files, err := gh.ListFilesNamesWithExtension([]string{"yaml"})
		assert.NoError(t, err)
		assert.Equal(t, []string{"k8s/deploy.yaml", "k8s/sub/svc.yaml"}, files, "path %q", path)
	}
}
