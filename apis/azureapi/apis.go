package azureapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kubescape/go-git-url/apis"
)

const (
	DEFAULT_HOST string = "azure.com"
	DEV_HOST     string = "dev.azure.com"
	SSH_DEV_HOST string = "ssh.dev.azure.com"
)

type IAzureAPI interface {
	GetRepoTree(owner, project, repo, branch string, headers *Headers) (*Tree, error)
	GetDefaultBranchName(owner, project, repo string, headers *Headers) (string, error)
	GetLatestCommit(owner, project, repo, branch string, headers *Headers) (*Commit, error)

	// GetRepoTreeOfCommit and GetCommit read a commit SHA, the methods above a branch
	GetRepoTreeOfCommit(owner, project, repo, sha string, headers *Headers) (*Tree, error)
	GetCommit(owner, project, repo, sha string, headers *Headers) (*Commit, error)

	// GetRepoTreeOfTag and GetCommitOfTag read a tag
	GetRepoTreeOfTag(owner, project, repo, tag string, headers *Headers) (*Tree, error)
	GetCommitOfTag(owner, project, repo, tag string, headers *Headers) (*Commit, error)
}

type AzureAPI struct {
	host       string
	httpClient *http.Client
}

func NewAzureAPI(host ...string) *AzureAPI {
	apiHost := DEV_HOST
	if len(host) > 0 && host[0] != "" {
		apiHost = host[0]
	}

	return &AzureAPI{
		host:       apiHost,
		httpClient: &http.Client{},
	}
}

func (az *AzureAPI) GetRepoTree(owner, project, repo, branch string, headers *Headers) (*Tree, error) {
	return az.getTree(apiRepoTree(az.apiHost(), owner, project, repo, branch), headers)
}

// GetRepoTreeOfCommit get the repo tree at a commit SHA
func (az *AzureAPI) GetRepoTreeOfCommit(owner, project, repo, sha string, headers *Headers) (*Tree, error) {
	return az.getTree(apiRepoTreeOfCommit(az.apiHost(), owner, project, repo, sha), headers)
}

// GetRepoTreeOfTag get the repo tree at a tag
func (az *AzureAPI) GetRepoTreeOfTag(owner, project, repo, tag string, headers *Headers) (*Tree, error) {
	return az.getTree(apiRepoTreeOfTag(az.apiHost(), owner, project, repo, tag), headers)
}

func (az *AzureAPI) getTree(treeAPI string, headers *Headers) (*Tree, error) {
	body, err := apis.HttpGet(az.httpClient, treeAPI, headers.ToMap())
	if err != nil {
		return nil, err
	}

	var tree Tree
	if err = json.Unmarshal([]byte(body), &tree); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response body from '%s', reason: %s", treeAPI, err.Error())
	}

	return &tree, nil

}

func (az *AzureAPI) GetDefaultBranchName(owner, project, repo string, headers *Headers) (string, error) {

	body, err := apis.HttpGet(az.httpClient, apiMetadata(az.apiHost(), owner, project, repo), headers.ToMap())
	if err != nil {
		return "", err
	}

	var data azureDefaultBranchAPI
	err = json.Unmarshal([]byte(body), &data)
	if err != nil {
		return "", err
	}
	for i := range data.BranchValue {
		if data.BranchValue[i].IsBaseVersion {
			return data.BranchValue[i].Name, nil
		}
	}

	errAPI := errors.New("unable to find default branch from the Azure API")
	return "", errAPI
}

func (az *AzureAPI) GetLatestCommit(owner, project, repo, branch string, headers *Headers) (*Commit, error) {
	return az.getCommit(apiLastCommitsOfBranch(az.apiHost(), owner, project, repo, branch), headers)
}

// GetCommit get the commit with the given SHA
func (az *AzureAPI) GetCommit(owner, project, repo, sha string, headers *Headers) (*Commit, error) {
	return az.getCommit(apiCommit(az.apiHost(), owner, project, repo, sha), headers)
}

// GetCommitOfTag get the commit a tag points to
func (az *AzureAPI) GetCommitOfTag(owner, project, repo, tag string, headers *Headers) (*Commit, error) {
	return az.getCommit(apiCommitOfTag(az.apiHost(), owner, project, repo, tag), headers)
}

func (az *AzureAPI) getCommit(commitsAPI string, headers *Headers) (*Commit, error) {
	body, err := apis.HttpGet(az.httpClient, commitsAPI, headers.ToMap())
	if err != nil {
		return nil, err
	}

	var data Commit
	err = json.Unmarshal([]byte(body), &data)
	if err != nil {
		return &data, err
	}
	return &data, nil
}

// Get latest commit data of path/file
func (az *AzureAPI) GetFileLatestCommit(owner, project, repo, branch, fullPath string, headers *Headers) ([]Commit, error) {

	body, err := apis.HttpGet(az.httpClient, apiLastCommitsOfPath(az.apiHost(), owner, project, repo, branch, fullPath), headers.ToMap())
	if err != nil {
		return nil, err
	}

	var data []Commit
	err = json.Unmarshal([]byte(body), &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

// APIRepoTree Azure tree api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/git/items/list?view=azure-devops-rest-7.0&tabs=HTTP#full-recursion-and-with-content-metadata
// Example: https://dev.azure.com/anubhav06/testing/_apis/git/repositories/testing/items?recursionLevel=Full&versionDescriptor.version=dev&api-version=5.1
func APIRepoTree(owner, project, repo, branch string) string {
	return apiRepoTree(DEV_HOST, owner, project, repo, branch)
}

// APIRaw Azure raw file api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/build/source-providers/get-file-contents?view=azure-devops-rest-7.0
// https://stackoverflow.com/questions/56281152/how-to-get-a-link-to-a-file-from-a-vso-repo/56283730#56283730
// Example: https://dev.azure.com/anubhav06/k8s-example/_apis/sourceProviders/tfsgit/filecontents?&repository=k8s-example&commitOrBranch=master&path=/volumes/cephfs/cephfs.yaml&api-version=7.0
func APIRaw(owner, project, repo, branch, path string) string {
	return apiRaw(DEV_HOST, owner, project, repo, branch, path)
}

// APIRawAtCommit uses Git Items because filecontents has no revision type.
func APIRawAtCommit(owner, project, repo, sha, path string) string {
	return apiRawItem(owner, project, repo, sha, "commit", path)
}

// APIRawAtTag uses Git Items because filecontents does not read tags.
func APIRawAtTag(owner, project, repo, tag, path string) string {
	return apiRawItem(owner, project, repo, tag, "tag", path)
}

func apiRawItem(owner, project, repo, version, versionType, path string) string {
	return fmt.Sprintf("https://%s/%s/%s/_apis/git/repositories/%s/items?path=%s&versionDescriptor.version=%s&versionDescriptor.versionType=%s&download=true&api-version=7.1",
		DEV_HOST, url.PathEscape(owner), url.PathEscape(project), url.PathEscape(repo), url.QueryEscape(path), url.QueryEscape(version), versionType)
}

// APIDefaultBranch Azure repo metadata api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/git/stats/list?view=azure-devops-rest-4.1&tabs=HTTP
// Example: https://dev.azure.com/anubhav06/k8s-example/_apis/git/repositories/k8s-example/stats/branches?api-version=4.1
func APIMetadata(owner, project, repo string) string {
	return apiMetadata(DEV_HOST, owner, project, repo)
}

// APILastCommits Azure last commit api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/git/commits/get-commits?view=azure-devops-rest-4.1&tabs=HTTP
// Example: https://dev.azure.com/anubhav06/k8s-example/_apis/git/repositories/k8s-example/commits?searchCriteria.$top=1&api-version=4.1
func APILastCommits(owner, project, repo string) string {
	return apiLastCommits(DEV_HOST, owner, project, repo)
}

// APILastCommitsOfBranch Azure last commit of specific branch api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/git/commits/get-commits?view=azure-devops-rest-4.1&tabs=HTTP
// Example: https://dev.azure.com/anubhav06/testing/_apis/git/repositories/testing/commits?searchCriteria.$top=1&searchCriteria.itemVersion.version=dev
func APILastCommitsOfBranch(owner, project, repo, branch string) string {
	return apiLastCommitsOfBranch(DEV_HOST, owner, project, repo, branch)
}

// APILastCommitsOfPath Azure last commit of specific branch api
// API Ref: https://learn.microsoft.com/en-us/rest/api/azure/devops/git/commits/get-commits?view=azure-devops-rest-4.1&tabs=HTTP
// Example: https://dev.azure.com/anubhav06/k8s-example/_apis/git/repositories/k8s-example/commits?searchCriteria.$top=1&searchCriteria.itemVersion.version=master&searchCriteria.itemPath=volumes/storageos/storageos-pod.yaml
func APILastCommitsOfPath(owner, project, repo, branch, path string) string {
	return apiLastCommitsOfPath(DEV_HOST, owner, project, repo, branch, path)
}

func (az *AzureAPI) apiHost() string {
	if az.host == "" {
		return DEV_HOST
	}
	return az.host
}

func apiRepoTree(host, owner, project, repo, branch string) string {
	return fmt.Sprintf("https://%s/%s/%s/_apis/git/repositories/%s/items?recursionLevel=Full&versionDescriptor.version=%s&api-version=5.1", host, owner, project, repo, url.QueryEscape(branch))
}

// Azure reads a version as a branch unless the version type says otherwise
func apiRepoTreeOfCommit(host, owner, project, repo, sha string) string {
	return apiRepoTree(host, owner, project, repo, sha) + "&versionDescriptor.versionType=commit"
}

func apiRepoTreeOfTag(host, owner, project, repo, tag string) string {
	return apiRepoTree(host, owner, project, repo, tag) + "&versionDescriptor.versionType=tag"
}

func apiRaw(host, owner, project, repo, branch, path string) string {
	return fmt.Sprintf("https://%s/%s/%s/_apis/sourceProviders/tfsgit/filecontents?&repository=%s&commitOrBranch=%s&path=%s", host, owner, project, repo, url.QueryEscape(branch), url.QueryEscape(path))
}

func apiMetadata(host, owner, project, repo string) string {
	return fmt.Sprintf("https://%s/%s/%s/_apis/git/repositories/%s/stats/branches?api-version=4.1", host, owner, project, repo)
}

func apiLastCommits(host, owner, project, repo string) string {
	return fmt.Sprintf("https://%s/%s/%s/_apis/git/repositories/%s/commits?searchCriteria.$top=1", host, owner, project, repo)
}

func apiLastCommitsOfBranch(host, owner, project, repo, branch string) string {
	return fmt.Sprintf("%s&searchCriteria.itemVersion.version=%s", apiLastCommits(host, owner, project, repo), url.QueryEscape(branch))
}

func apiCommit(host, owner, project, repo, sha string) string {
	return apiLastCommitsOfBranch(host, owner, project, repo, sha) + "&searchCriteria.itemVersion.versionType=commit"
}

func apiCommitOfTag(host, owner, project, repo, tag string) string {
	return apiLastCommitsOfBranch(host, owner, project, repo, tag) + "&searchCriteria.itemVersion.versionType=tag"
}

func apiLastCommitsOfPath(host, owner, project, repo, branch, path string) string {
	return fmt.Sprintf("%s&searchCriteria.itemPath=%s", apiLastCommitsOfBranch(host, owner, project, repo, branch), url.QueryEscape(path))
}
