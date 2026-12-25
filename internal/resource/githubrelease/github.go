package githubrelease

import (
	"context"
	"fmt"

	"github.com/google/go-github/v62/github"
)

type Release struct {
	TagName string
	Assets  []Asset
}

type Asset struct {
	Name   string
	URL    string
	Digest string
}

// GitHub defines a wrapper to calling the github client
type GitHub interface {
	ListReleases(request *ListRequest) ([]*Release, error)
}

type githubClient struct {
	client *github.Client
}

// ListRequest defines the list parameters
type ListRequest struct {
	Owner      string
	Repository string
}

// NewGitHubClient creates a new GitHub client, optionally authenticated with a token.
func NewGitHubClient(token string) GitHub {
	client := github.NewClient(nil)
	if token != "" {
		client = client.WithAuthToken(token)
	}
	return &githubClient{client: client}
}

func (g *githubClient) ListReleases(request *ListRequest) ([]*Release, error) {
	listOptions := &github.ListOptions{Page: 1, PerPage: 100}
	releases := []*Release{}
	for {
		url := fmt.Sprintf("repos/%s/%s/releases?page=%d&per_page=%d",
			request.Owner, request.Repository, listOptions.Page, listOptions.PerPage)
		req, err := g.client.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		var page []struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name               string `json:"name"`
				BrowserDownloadURL string `json:"browser_download_url"`
				Digest             string `json:"digest"`
			} `json:"assets"`
		}
		response, err := g.client.Do(context.Background(), req, &page)
		if err != nil {
			return nil, err
		}
		for _, release := range page {
			entry := &Release{TagName: release.TagName}
			for _, asset := range release.Assets {
				entry.Assets = append(entry.Assets, Asset{
					Name:   asset.Name,
					URL:    asset.BrowserDownloadURL,
					Digest: asset.Digest,
				})
			}
			releases = append(releases, entry)
		}
		if response.NextPage == 0 {
			break
		}
		listOptions.Page = response.NextPage
	}
	return releases, nil
}
