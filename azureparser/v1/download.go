package v1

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
	headers := az.headers()
	var errs map[string]error
	files := map[string][]byte{}
	for _, path := range paths {
		url, file, err := az.azureAPI.DownloadFile(
			az.GetOwnerName(), az.GetProjectName(), az.GetRepoName(),
			az.GetBranchName(), path, az.isCommit, headers,
		)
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
