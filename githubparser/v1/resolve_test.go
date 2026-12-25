package v1

import (
	"testing"

	"github.com/kubescape/go-git-url/apis/githubapi"
	"github.com/stretchr/testify/require"
)

func TestResolveRef(t *testing.T) {
	refs := []string{"refs/tags/feature", "refs/heads/feature/foo", "refs/tags/release/v1", "refs/heads/release/v1", "refs/tags/feature/foo/file.yaml"}
	reversed := make([]string, len(refs))
	for i, ref := range refs {
		reversed[len(refs)-1-i] = ref
	}
	for _, tc := range []struct {
		url, ref, branch, tag, path string
	}{
		{"https://github.com/o/r/tree/refs/heads/feature/foo", "refs/heads/feature/foo", "feature/foo", "", ""},
		{"https://github.com/o/r/tree/refs/tags/release/v1/dir", "refs/tags/release/v1", "", "release/v1", "dir"},
		{"https://github.com/o/r/tree/feature/docs", "refs/tags/feature", "", "feature", "docs"},
		{"https://github.com/o/r/tree/feature/foo/dir", "refs/heads/feature/foo", "feature/foo", "", "dir"},
		{"https://github.com/o/r/tree/refs/tags/feature/foo", "refs/tags/feature", "", "feature", "foo"},
		{"https://github.com/o/r/tree/release/v1", "refs/heads/release/v1", "release/v1", "", ""},
		{"https://github.com/o/r/blob/feature/foo/file.yaml", "refs/heads/feature/foo", "feature/foo", "", "file.yaml"},
		{"https://github.com/o/r/raw/refs/tags/release/v1/file.yaml", "refs/tags/release/v1", "", "release/v1", "file.yaml"},
		{"https://raw.githubusercontent.com/o/r/refs/heads/feature/foo/file.yaml", "refs/heads/feature/foo", "feature/foo", "", "file.yaml"},
	} {
		t.Run(tc.url, func(t *testing.T) {
			for _, names := range [][]string{refs, reversed} {
				gh, err := NewGitHubParserWithURL(tc.url)
				require.NoError(t, err)
				require.NoError(t, gh.ResolveRef(names))
				require.Equal(t, tc.ref, gh.GetRef())
				require.Equal(t, tc.branch, gh.GetBranchName())
				require.Equal(t, tc.tag, gh.GetTag())
				require.Equal(t, tc.path, gh.GetPath())
			}
		})
	}
}

func TestResolveRefNoMatch(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/blob/refs/heads/feature/foobar/file.yaml")
	require.NoError(t, err)
	require.Error(t, gh.ResolveRef([]string{"refs/heads/feature/foo", "refs/tags/feature/foobar", "refs/heads/feature/foobar/file.yaml"}))
	require.Equal(t, "refs/heads/feature", gh.GetRef())
	require.Equal(t, "foobar/file.yaml", gh.GetPath())
	require.NoError(t, gh.ResolveRef([]string{"refs/heads/feature/foobar"}))
	require.Equal(t, "file.yaml", gh.GetPath())
	require.NoError(t, gh.Parse("https://github.com/o/r"))
	require.Error(t, gh.ResolveRef(nil))
	require.Empty(t, gh.GetRef())
}

func TestResolvedRefTreeAndCommit(t *testing.T) {
	for ref, content := range map[string]string{"refs/heads/feature/foo": "feature-branch", "refs/tags/release/v1": "release-tag"} {
		t.Run(ref, func(t *testing.T) {
			gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/" + ref + "/dir")
			require.NoError(t, err)
			gh.gitHubAPI = &sameNamedRefsAPI{}
			require.NoError(t, gh.ResolveRef([]string{ref}))
			files, err := gh.ListFilesNames()
			require.NoError(t, err)
			require.Equal(t, []string{content + ".yaml"}, files)
			commit, err := gh.GetLatestCommit()
			require.NoError(t, err)
			require.Equal(t, content+"-sha", commit.SHA)
		})
	}
}

func TestResolvedRefURLPaths(t *testing.T) {
	const ref = "refs/heads/feature/foo%zz#1"
	const escaped = "refs/heads/feature/foo%25zz%231"
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/feature/foo%25zz%231/docs")
	require.NoError(t, err)
	require.NoError(t, gh.ResolveRef([]string{ref}))
	require.Equal(t, ref, gh.GetRef())
	require.Equal(t, "docs", gh.GetPath())
	gh.gitHubAPI = &sameNamedRefsAPI{}
	files, err := gh.ListFilesNames()
	require.NoError(t, err)
	require.Equal(t, []string{"escaped-branch.yaml"}, files)
	commit, err := gh.GetLatestCommit()
	require.NoError(t, err)
	require.Equal(t, "escaped-branch-sha", commit.SHA)

	// The parser receives decoded tree entries, while direct callers of
	// the URL builder can already have escaped both the ref and filename.
	const raw = "https://raw.githubusercontent.com/o/r/" + escaped + "/docs/a%23b%25%3F.yaml"
	require.Equal(t, []string{raw}, gh.pathsToURLs([]string{"docs/a#b%?.yaml"}))
	require.Equal(t, raw, githubapi.APIRaw("o", "r", escaped, "docs/a%23b%25%3F.yaml"))
}

func TestResolveRefWithRefreshedNames(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/tree/feature/foo/docs")
	require.NoError(t, err)
	refs := []string{"refs/tags/feature"}
	require.NoError(t, gh.ResolveRef(refs))
	require.Equal(t, "feature", gh.GetTag())

	refs = append(refs, "refs/heads/feature/foo")
	require.NoError(t, gh.ResolveRef(refs))
	require.Equal(t, "refs/heads/feature/foo", gh.GetRef())
	require.Empty(t, gh.GetTag())
	require.Equal(t, "docs", gh.GetPath())

	require.NoError(t, gh.Parse("https://github.com/o/r/tree/refs/tags/feature/foo/docs"))
	require.NoError(t, gh.ResolveRef(refs))
	require.Equal(t, "refs/tags/feature", gh.GetRef())
	require.Equal(t, "foo/docs", gh.GetPath())
}

func TestDecodedOverridesWithoutResolveRef(t *testing.T) {
	gh, err := NewGitHubParserWithURL("https://github.com/o/r/blob/main/file.yaml")
	require.NoError(t, err)
	gh.SetBranchName("feature/a#1")
	gh.SetPath("docs/100%.yaml")
	files, err := gh.ListFilesNames()
	require.NoError(t, err)
	require.Equal(t, []string{"docs/100%.yaml"}, files)
	require.Equal(t, []string{"https://raw.githubusercontent.com/o/r/feature/a%231/docs/100%25.yaml"}, gh.pathsToURLs(files))

	// A percent sequence can be part of a literal Git name.
	gh.SetBranchName("feature/a%231")
	gh.SetPath("docs/a%23b")
	files, err = gh.ListFilesNames()
	require.NoError(t, err)
	require.Equal(t, []string{"https://raw.githubusercontent.com/o/r/feature/a%25231/docs/a%2523b"}, gh.pathsToURLs(files))
}
