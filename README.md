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
 
### Migrating consumers of explicit GitHub tags

Starting with [v0.0.42](https://github.com/kubescape/go-git-url/releases/tag/v0.0.42),
`https://github.com/o/r/tree/refs/tags/v1` gives an empty `GetBranchName()`
and a `GetTag()` of `v1`. A repository root also has an empty branch. A
caller that defaults both to HEAD can silently read different files.

Before upgrading, check every place that selects a revision or caches a clone.
Keep existing commit handling. For parsers that expose an explicit tag, read
it before falling back to the default branch. The optional interface works
with both GitHub and Azure DevOps without changing `IGitURL` implementations.

```go
func explicitTag(repo giturl.IGitURL) string {
    if tagged, ok := repo.(interface{ GetTag() string }); ok {
        return tagged.GetTag()
    }
    return ""
}
```

- Fetch a nonempty tag as `refs/tags/<tag>`, even if a branch has the same
  name. Report a missing tag instead of retrying against HEAD. A plain
  `tree/v1` remains ambiguous and follows the caller's existing policy.
- Include revision kind and name in cache keys. Keep the default branch,
  a branch named `v1` and the tag `v1` in separate workspaces.
- Test an explicit tag with different files from the default branch, then
  request both through the same cache. Check the files and commit IDs.

[Kubescape #7228](https://github.com/kubescape/kubescape/pull/7228) shows
the consumer changes. For older release branches, backport equivalent
handling before updating the dependency. A consumer pinned to an older
parser must also update the library to recognize these GitHub tag URLs.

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
