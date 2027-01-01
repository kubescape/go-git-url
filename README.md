# GIT Parser

The `git-parser` is a package meant for parsing git urls

This package also enables listing all files based on there extension

## Parser

### Supported parsers

* GitHub
* GitLab
* Azure

### Parse a git URL

```go
package main

import (
	"fmt"

	giturl "github.com/kubescape/go-git-url"
)

func main() {

    fullURl := "https://github.com/kubescape/go-git-url"
	gitURL, err := giturl.NewGitURL(fullURl) // initialize and parse the URL
	if err != nil {
		// do something
	}

	fmt.Printf(gitURL.GetHostName())  // github.com
	fmt.Printf(gitURL.GetOwnerName()) // kubescape
	fmt.Printf(gitURL.GetRepoName())  // go-git-url
}
```
 
### Self-hosted GitLab

For a self-hosted instance, pass its configured hostname and any non-default port
to the GitLab parser. Use the same parser for URL parsing and API operations.

```go
import gitlab "github.com/kubescape/go-git-url/gitlabparser/v1"

// Inside your function:
repo, err := gitlab.NewGitLabParserWithURL("code.example.org:8443", fullURL)
```

## Git API support

### Supported APIs

* GitHub
> It is recommended to use a [GitHub token](https://docs.github.com/en/enterprise-server@3.4/authentication/keeping-your-account-and-data-secure/creating-a-personal-access-token). Set the GitHub token in the `GITHUB_TOKEN` env

* GitLab
> It is recommended to use a [GitLab token](https://docs.gitlab.com/ee/user/profile/personal_access_tokens.html#create-a-personal-access-token). Set the GitLab token in the `GITLAB_TOKEN` env

* Azure
> It is recommended to use a [Azure token](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops&tabs=Windows#create-a-pat). Set the Azure token in the `AZURE_TOKEN` env

Azure URLs with `?version=GC<commit-id>` require the full 40-digit hexadecimal
commit ID. The tree, commit metadata and bulk downloads all request that commit.
Omit `version` to use the default branch. An explicit empty `?version=` is invalid.
Downloads use [Git Items](https://learn.microsoft.com/en-us/rest/api/azure/devops/git/items/get?view=azure-devops-rest-7.1)
with an explicit commit type because the `filecontents` endpoint only accepts
`commitOrBranch`. The returned file and error maps use the download URLs as keys.
Use `?version=GB<branch>` for a branch, even if its name looks like a commit ID.

### List files and directories
```go

// List all files and directories names
all, err := gitURL.ListAllNames()

// List all files names
files, err := gitURL.ListFilesNames()

// List all directories names
dirs, err := gitURL.ListDirsNames()

// List files names with the listed extensions
extensions := []string{"yaml", "json"}
files, err := gitURL.ListFilesNamesWithExtension(extensions)

```		

Different URL support ->
```go
 
basicURL, err := giturl.NewGitURL("https://github.com/kubescape/go-git-url") 
 
nestedURL, err := giturl.NewGitURL("https://github.com/kubescape/go-git-url/tree/master/files")  

fileApiURL, err := giturl.NewGitURL("https://github.com/kubescape/go-git-url/blob/master/files/file0.json")  

fileRawURL, err := giturl.NewGitURL("https://raw.githubusercontent.com/kubescape/go-git-url/master/files/file0.json") 

```
### Download files
```go

// Download all files
all, err := gitURL.DownloadAllFiles()

// Download all files with the listed extensions
extensions := []string{"yaml", "json"}
files, err := gitURL.DownloadFilesWithExtension(extensions)

```	 

### GitHub branches and tags with slashes

Parsing is offline. In `tree/feature/foo/docs`, the parser initially sees
`feature` as the revision and `foo/docs` as the path. To distinguish a branch
called `feature/foo` from a directory called `foo`, pass the repository's
full branch and tag names to `ResolveRef` on the GitHub parser before using
the getters, listing files or fetching a commit.

```go
// import github "github.com/kubescape/go-git-url/githubparser/v1"
repo, err := github.NewGitHubParserWithURL("https://github.com/o/r/tree/feature/foo/docs")
if err != nil {
    return err
}
refs := []string{"refs/tags/feature", "refs/heads/feature/foo"}
if err := repo.ResolveRef(refs); err != nil {
    return err
}
// repo.GetRef() == "refs/heads/feature/foo", repo.GetPath() == "docs"
```

Use a complete, current list, for example the second column of
`git ls-remote --refs --heads --tags <remote>`. The resolver makes no requests.
It chooses the longest whole name that fits, keeping a filename for blob and
raw links. Explicit `refs/heads/` and `refs/tags/` restrict the search. If
an unqualified name matches both, the branch wins. A missing match returns
an error without changing the parser. Skip resolution for repository roots
and commit IDs.

Supply the ref names exactly as Git advertises them, without URL encoding.
The parser escapes the resolved name and filenames when constructing
requests. Direct callers of the low-level `githubapi` URL builders should
continue to supply URL-escaped path data.

When upgrading, remove any URL escaping before calling GitHub's
`SetBranchName` or `SetPath`, even if you do not call `ResolveRef`. Pass
`feature/a#1` and `docs/100%.yaml` directly. The parser encodes them as
`feature/a%231` and `docs/100%25.yaml` in requests. If your input comes
from a URL, use its decoded path. A literal `%23` in a Git name stays
distinct from `#`.
