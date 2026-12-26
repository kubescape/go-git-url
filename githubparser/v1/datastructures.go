package v1

import "github.com/kubescape/go-git-url/apis/githubapi"

type GitHubURL struct {
	host   string // default is github
	owner  string // repo owner
	repo   string // repo name
	branch string // empty for a known tag
	tag    string // explicit or resolved tag
	ref    string // refs/heads/<branch> or refs/tags/<tag> when explicit or resolved
	path   string
	token  string // github token
	isFile bool   // is the URL is pointing to a file or not

	// Only the namespace supplied by the URL constrains later resolutions.
	refNamespace string
	gitHubAPI    githubapi.IGitHubAPI
}
