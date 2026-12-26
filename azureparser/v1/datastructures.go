package v1

import "github.com/kubescape/go-git-url/apis/azureapi"

type AzureURL struct {
	host     string
	owner    string // repo owner
	repo     string // repo name
	project  string
	branch   string
	isCommit bool // branch holds a commit SHA
	tag      string
	path     string
	token    string // azure token
	isFile   bool   // is the URL is pointing to a file or not
	// username string
	// password string

	azureAPI interface {
		azureapi.IAzureAPI
		DownloadFile(owner, project, repo, revision, path string, isCommit bool, headers *azureapi.Headers) (string, []byte, error)
	}
}
