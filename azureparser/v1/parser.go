package v1

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	giturl "github.com/chainguard-dev/git-urls"
	"github.com/kubescape/go-git-url/apis"
	"github.com/kubescape/go-git-url/apis/azureapi"
)

const HOST = "azure.com"
const HOST_DEV = "dev.azure.com"
const HOST_PROD = "prod.azure.com"

var commitID = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

// NewAzureParser empty instance of a azure parser
func NewAzureParser() *AzureURL {

	return &AzureURL{
		azureAPI: azureapi.NewAzureAPI(),
		host:     HOST,
		token:    os.Getenv("AZURE_TOKEN"),
	}
}

// NewAzureParserWithURL parsed instance of a azure parser
func NewAzureParserWithURL(fullURL string) (*AzureURL, error) {
	az := NewAzureParser()

	if err := az.Parse(fullURL); err != nil {
		return az, err
	}

	return az, nil
}

func (az *AzureURL) GetURL() *url.URL {
	return &url.URL{
		Scheme: "https",
		Host:   az.host,
		Path:   fmt.Sprintf("%s/%s/_git/%s", az.GetOwnerName(), az.GetProjectName(), az.GetRepoName()),
	}
}

func IsHostAzure(host string) bool {
	switch strings.ToLower(host) {
	case HOST, HOST_DEV, HOST_PROD, azureapi.SSH_DEV_HOST:
		return true
	}
	return false
}

func (az *AzureURL) GetProvider() string    { return apis.ProviderAzure.String() }
func (az *AzureURL) GetHostName() string    { return az.host }
func (az *AzureURL) GetProjectName() string { return az.project }
func (az *AzureURL) GetBranchName() string  { return az.branch }
func (az *AzureURL) GetTag() string         { return az.tag }
func (az *AzureURL) GetOwnerName() string   { return az.owner }
func (az *AzureURL) GetRepoName() string    { return az.repo }
func (az *AzureURL) GetPath() string        { return az.path }
func (az *AzureURL) GetToken() string       { return az.token }
func (az *AzureURL) GetHttpCloneURL() string {
	return az.GetURL().String()
}

func (az *AzureURL) SetOwnerName(o string)         { az.owner = o }
func (az *AzureURL) SetProjectName(project string) { az.project = project }
func (az *AzureURL) SetRepoName(r string)          { az.repo = r }
func (az *AzureURL) SetBranchName(branch string)   { az.branch, az.isCommit = branch, false }
func (az *AzureURL) SetTag(tag string)             { az.tag = tag }
func (az *AzureURL) SetPath(p string)              { az.path = p }
func (az *AzureURL) SetToken(token string)         { az.token = token }

// Parse URL
func (az *AzureURL) Parse(fullURL string) error {
	parsedURL, err := giturl.Parse(fullURL)
	if err != nil {
		return err
	}
	if !IsHostAzure(parsedURL.Hostname()) {
		return fmt.Errorf("repository host '%s' not supported", parsedURL.Hostname())
	}
	// A rejected URL must not clear an existing commit pin.
	next := *az
	next.SetBranchName("")
	next.tag, next.path = "", ""
	host := strings.ToLower(apis.HostWithPort(parsedURL))
	if strings.EqualFold(parsedURL.Hostname(), azureapi.SSH_DEV_HOST) {
		host = strings.TrimPrefix(host, "ssh.")
		err = next.parseHostSSH(parsedURL)
	} else {
		err = next.parseHostHTTP(parsedURL)
	}
	if err != nil {
		return err
	}
	next.host = host
	next.azureAPI = azureapi.NewAzureAPI(host)
	*az = next
	return nil
}

func (az *AzureURL) parseHostSSH(parsedURL *url.URL) error {
	splittedRepo := strings.FieldsFunc(parsedURL.Path, func(c rune) bool { return c == '/' }) // trim empty fields from returned slice

	if len(splittedRepo) < 3 || len(splittedRepo) > 5 {
		return fmt.Errorf("expecting v/<user>/<project>/<repo> in url path, received: '%s'", parsedURL.Path)
	}

	index := 0
	if len(splittedRepo) == 4 {
		index++
	}
	az.owner = splittedRepo[index]
	az.project = splittedRepo[index+1]
	az.repo = splittedRepo[index+2]

	return nil
}
func (az *AzureURL) parseHostHTTP(parsedURL *url.URL) error {
	splittedRepo := strings.FieldsFunc(parsedURL.Path, func(c rune) bool { return c == '/' }) // trim empty fields from returned slice
	// Preserve the explicit <user>/<project>/_git/<repo> interpretation
	// when it also resembles shorthand. Azure shorthand omits a project
	// whose name is the same as the repository: <user>/_git/<repo>.
	explicit := len(splittedRepo) >= 4 && splittedRepo[2] == "_git"
	if !explicit && len(splittedRepo) > 2 && splittedRepo[1] == "_git" {
		splittedRepo = append([]string{splittedRepo[0], splittedRepo[2]}, splittedRepo[1:]...)
	}
	if len(splittedRepo) < 4 || splittedRepo[2] != "_git" {
		return fmt.Errorf("expecting <user>/<project>/_git/<repo> in url path, received: '%s'", parsedURL.Path)
	}
	az.owner = splittedRepo[0]
	az.project = splittedRepo[1]
	az.repo = splittedRepo[3]

	// URL.Query silently drops malformed values, which could turn a bad
	// commit selector into a request for the default branch.
	query, err := url.ParseQuery(parsedURL.RawQuery)
	if err != nil {
		return fmt.Errorf("invalid Azure URL query: %w", err)
	}
	if versions, ok := query["version"]; ok {
		if len(versions) > 1 {
			return fmt.Errorf("multiple Azure version selectors")
		}
		v := versions[0]
		if v == "" {
			return fmt.Errorf("empty Azure version selector")
		}
		if strings.HasPrefix(v, "GB") {
			az.branch = strings.TrimPrefix(v, "GB")
		}
		if strings.HasPrefix(v, "GT") {
			az.tag = strings.TrimPrefix(v, "GT")
		}
		if strings.HasPrefix(v, "GC") {
			sha := strings.TrimPrefix(v, "GC")
			if !commitID.MatchString(sha) {
				return fmt.Errorf("Azure version=GC requires a 40-character hexadecimal commit ID")
			}
			az.branch, az.isCommit = sha, true
		}
	}

	if v := query.Get("path"); v != "" {
		az.path = v
	}

	return nil
}

// Set the default brach of the repo
func (az *AzureURL) SetDefaultBranchName() error {

	branch, err := az.azureAPI.GetDefaultBranchName(az.GetOwnerName(), az.GetProjectName(), az.GetRepoName(), az.headers())

	if err != nil {
		return err
	}
	az.SetBranchName(branch)
	return nil
}

func (az *AzureURL) headers() *azureapi.Headers {
	return &azureapi.Headers{Token: az.GetToken()}
}
