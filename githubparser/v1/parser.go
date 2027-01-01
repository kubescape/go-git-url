package v1

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	giturl "github.com/chainguard-dev/git-urls"
	"github.com/kubescape/go-git-url/apis"
	"github.com/kubescape/go-git-url/apis/githubapi"
)

// NewGitHubParser empty instance of a github parser
func NewGitHubParser() *GitHubURL {

	return &GitHubURL{
		gitHubAPI: githubapi.NewGitHubAPI(),
		host:      githubapi.DEFAULT_HOST,
		token:     os.Getenv("GITHUB_TOKEN"),
	}
}

// NewGitHubParserWithURL parsed instance of a github parser
func NewGitHubParserWithURL(fullURL string) (*GitHubURL, error) {
	gh := NewGitHubParser()

	if err := gh.Parse(fullURL); err != nil {
		return gh, err
	}

	return gh, nil
}

// Escape decoded GitHub names once, when handing them to the URL builders.
// Keep slashes between ref and file path components.
func escapePath(path string) string {
	return (&url.URL{Path: path}).EscapedPath()
}

func (gh *GitHubURL) GetURL() *url.URL {
	return &url.URL{
		Scheme: "https",
		Host:   gh.GetHostName(),
		Path:   fmt.Sprintf("%s/%s", gh.GetOwnerName(), gh.GetRepoName()),
	}
}
func IsHostGitHub(host string) bool {
	host = strings.ToLower(host)
	return host == githubapi.DEFAULT_HOST || host == githubapi.RAW_HOST || host == githubapi.SUBDOMAIN_HOST
}

func (gh *GitHubURL) GetProvider() string  { return apis.ProviderGitHub.String() }
func (gh *GitHubURL) GetHostName() string  { return gh.host }
func (gh *GitHubURL) GetOwnerName() string { return gh.owner }
func (gh *GitHubURL) GetRepoName() string  { return gh.repo }
func (gh *GitHubURL) GetPath() string      { return gh.path }
func (gh *GitHubURL) GetToken() string     { return gh.token }
func (gh *GitHubURL) GetHttpCloneURL() string {
	return fmt.Sprintf("https://github.com/%s/%s.git", gh.GetOwnerName(), gh.GetRepoName())
}

// GetBranchName returns the branch, or the branch or tag that a URL such as
// /tree/<name> names without saying which one it is. It is empty when the URL
// names a tag by its full ref or ResolveRef selects a tag. GetTag returns that tag, like in
// the Azure DevOps parser.
func (gh *GitHubURL) GetBranchName() string { return gh.branch }

// GetTag returns the tag when explicitly named or selected by ResolveRef,
// and "" for any other URL.
func (gh *GitHubURL) GetTag() string { return gh.tag }

// GetRef returns the revision to fetch from GitHub. When the URL names the full
// ref or ResolveRef has selected one, that ref is returned, so that a
// branch and a tag with the same name are told apart. Otherwise it is the name
// GetBranchName returns.
func (gh *GitHubURL) GetRef() string {
	if gh.ref != "" {
		return gh.ref
	}
	return gh.branch
}

func (gh *GitHubURL) SetOwnerName(o string) { gh.owner = o }
func (gh *GitHubURL) SetRepoName(r string)  { gh.repo = r }

// SetBranchName takes a decoded Git branch name. The parser escapes it
// when constructing request URLs, including when ResolveRef is not used.
func (gh *GitHubURL) SetBranchName(branch string) {
	gh.branch = branch
	gh.tag, gh.ref, gh.refNamespace = "", "", "" // the name set here is not qualified
}

// SetPath takes a decoded repository path. A literal percent sign is part
// of the filename and is escaped when constructing the raw file URL.
func (gh *GitHubURL) SetPath(p string)      { gh.path = p }
func (gh *GitHubURL) SetToken(token string) { gh.token = token }

// escapePath escapes a branch, a tag or a file path for the githubapi URL
// builders, which put their arguments in the URL as they are. The names kept in
// the parser are decoded, so each is escaped once, here. The slashes are kept.
func escapePath(path string) string {
	segments := strings.Split(path, "/")
	for i := range segments {
		segments[i] = url.PathEscape(segments[i])
	}
	return strings.Join(segments, "/")
}

// Parse URL
func (gh *GitHubURL) Parse(fullURL string) error {
	parsedURL, err := giturl.Parse(fullURL)
	if err != nil {
		return err
	}

	// Drop what an earlier URL left, so a reused parser describes only this one
	gh.branch, gh.tag, gh.ref, gh.path, gh.isFile = "", "", "", "", false
	gh.refNamespace = ""

	// Hostname, not Host, so that a URL with an explicit port is still recognized
	isRawHost := strings.EqualFold(parsedURL.Hostname(), githubapi.RAW_HOST)
	if isRawHost {
		gh.isFile = true
	}

	index := 0
	rawLink := false

	splittedRepo := strings.FieldsFunc(parsedURL.Path, func(c rune) bool { return c == '/' }) // trim empty fields from returned slice
	if len(splittedRepo) < 2 {
		return fmt.Errorf("expecting <user>/<repo> in url path, received: '%s'", parsedURL.Path)
	}
	gh.owner = splittedRepo[index]
	index += 1
	gh.repo = strings.TrimSuffix(splittedRepo[index], ".git")
	index += 1

	// root of repo
	if len(splittedRepo) < index+1 {
		return nil
	}

	// is file or dir. raw.githubusercontent.com has none of these segments, so
	// there "blob", "tree" or "raw" is the name of a branch.
	if !isRawHost {
		switch splittedRepo[index] {
		case "blob":
			gh.isFile = true
			index += 1
		case "tree":
			gh.isFile = false
			index += 1
		case "raw":
			// github.com/<owner>/<repo>/raw/<branch>/<path> serves the file itself.
			// It is a file only once a path follows the branch (see below).
			rawLink = true
			index += 1
		}
	}

	if len(splittedRepo) < index+1 {
		return nil
	}

	// GitHub's Raw button links to refs/heads/<branch>/<path>, and a tag can be
	// written as refs/tags/<tag>. A branch and a tag can share a name, so the full
	// ref is kept for GetRef.
	if len(splittedRepo) > index+2 && splittedRepo[index] == "refs" &&
		(splittedRepo[index+1] == "heads" || splittedRepo[index+1] == "tags") {
		gh.refNamespace = "refs/" + splittedRepo[index+1] + "/"
		gh.ref = gh.refNamespace + splittedRepo[index+2]
		index += 2
		if splittedRepo[index-1] == "tags" {
			gh.tag = splittedRepo[index]
		} else {
			gh.branch = splittedRepo[index]
		}
	} else {
		gh.branch = splittedRepo[index]
	}
	index += 1

	if len(splittedRepo) < index+1 {
		return nil
	}
	gh.path = strings.Join(splittedRepo[index:], "/")
	if rawLink {
		gh.isFile = true
	}

	return nil
}

// Set the default brach of the repo
func (gh *GitHubURL) SetDefaultBranchName() error {
	branch, err := gh.gitHubAPI.GetDefaultBranchName(gh.GetOwnerName(), gh.GetRepoName(), gh.headers())
	if err != nil {
		return err
	}
	gh.SetBranchName(branch)
	return nil
}

func (gh *GitHubURL) headers() *githubapi.Headers {
	return &githubapi.Headers{Token: gh.GetToken()}
}
