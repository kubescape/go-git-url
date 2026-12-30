package v1

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/kubescape/go-git-url/apis/githubapi"
)

// DownloadAllFiles download files from git repo tree
// return map of (url:file, url:error)
func (gh *GitHubURL) DownloadAllFiles() (map[string][]byte, map[string]error) {
	files, err := gh.ListFilesNames()
	if err != nil {
		return nil, map[string]error{"": err} // TODO - update error
	}
	return downloadFiles(gh.pathsToURLs(files), gh.headers())
}

// DownloadFilesWithExtension download files from git repo tree based on file extension
// return map of (url:file, url:error)
func (gh *GitHubURL) DownloadFilesWithExtension(filesExtensions []string) (map[string][]byte, map[string]error) {
	files, err := gh.ListFilesNamesWithExtension(filesExtensions)
	if err != nil {
		return nil, map[string]error{"": err} // TODO - update error
	}

	return downloadFiles(gh.pathsToURLs(files), gh.headers())
}

// DownloadFiles download files from git repo. Call ListAllNames/ListFilesNamesWithExtention before calling this function
// return map of (url:file, url:error)
func downloadFiles(urls []string, headers *githubapi.Headers) (map[string][]byte, map[string]error) {
	var errs map[string]error
	files := map[string][]byte{}
	for i := range urls {

		file, err := downloadFile(urls[i], headers)
		if err != nil {
			if errs == nil {
				errs = map[string]error{}
			}
			errs[urls[i]] = err
			continue
		}
		files[urls[i]] = file
	}
	return files, errs
}

// download single file
func downloadFile(url string, headers *githubapi.Headers) ([]byte, error) {
	resp, err := getFile(url, headers.ToMap())
	if err != nil {
		return nil, err
	}
	if headers.Token != "" && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized) {
		// GitHub answers 404 to a token it does not accept, such as an expired
		// one, even for a public file. Anonymous requests can still read those.
		resp.Body.Close()
		if resp, err = getFile(url, nil); err != nil {
			return nil, err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || 301 < resp.StatusCode {
		return nil, fmt.Errorf("failed to download file, url: '%s', status code: %s", url, resp.Status)
	}
	return streamToByte(resp.Body)
}

func getFile(url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return http.DefaultClient.Do(req)
}

func streamToByte(stream io.Reader) ([]byte, error) {
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(stream); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (gh *GitHubURL) pathsToURLs(files []string) []string {
	var rawURLs []string
	for i := range files {
		rawURLs = append(rawURLs, githubapi.APIRaw(gh.GetOwnerName(), gh.GetRepoName(), escapePath(gh.GetRef()), escapePath(files[i])))
	}
	return rawURLs
}
