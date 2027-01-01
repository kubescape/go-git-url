package v1

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/kubescape/go-git-url/apis/azureapi"
)

// DownloadAllFiles download files from git repo tree
// return map of (url:file, url:error)
func (az *AzureURL) DownloadAllFiles() (map[string][]byte, map[string]error) {

	files, err := az.ListFilesNames()
	if err != nil {
		return nil, map[string]error{"": err} // TODO - update error
	}
	return az.downloadFiles(files)
}

// DownloadFilesWithExtension download files from git repo tree based on file extension
// return map of (url:file, url:error)
func (az *AzureURL) DownloadFilesWithExtension(filesExtensions []string) (map[string][]byte, map[string]error) {
	files, err := az.ListFilesNamesWithExtension(filesExtensions)
	if err != nil {
		return nil, map[string]error{"": err} // TODO - update error
	}

	return az.downloadFiles(files)
}

func (az *AzureURL) downloadFiles(paths []string) (map[string][]byte, map[string]error) {
	raw, version := azureapi.APIRaw, az.GetBranchName()
	switch {
	case az.GetTag() != "":
		raw, version = azureapi.APIRawAtTag, az.GetTag()
	case az.isCommit:
		raw = azureapi.APIRawAtCommit
	}
	headers := az.headers().ToMap()
	var errs map[string]error
	files := map[string][]byte{}
	for _, path := range paths {
		url := raw(az.GetOwnerName(), az.GetProjectName(), az.GetRepoName(), version, path)
		file, err := downloadFile(url, headers)
		if err != nil {
			if errs == nil {
				errs = map[string]error{}
			}
			errs[url] = err
			continue
		}
		files[url] = file
	}
	return files, errs
}

// download single file
func downloadFile(url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download file, url: '%s', status code: %s", url, resp.Status)
	}
	return streamToByte(resp.Body)
}

func streamToByte(stream io.Reader) ([]byte, error) {
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(stream); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
