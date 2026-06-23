package ghclient

import (
	"context"
	"fmt"

	"github.com/google/go-github/v88/github"
)

func GetRepos(client *GhClient, ctx context.Context, topic string, maxResults int) ([]*github.Repository, error) {
	if client.client == nil {
		return nil, fmt.Errorf("(FATAL) >> GitHub client is not initialized")
	}

	query := fmt.Sprintf("%s in:name", topic)
	opts := &github.SearchOptions{
		Sort:        "stars",
		Order:       "desc",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	repos := make([]*github.Repository, 0, maxResults)

	for {
		res, resp, err := client.client.Search.Repositories(ctx, query, opts)
		if err != nil {
			return nil, fmt.Errorf("(ERROR) >> Repositories search failed: %q", err)
		}

		for _, repo := range res.GetRepositories() {
			if len(repos) >= maxResults {
				break
			}

			repos = append(repos, repo)
		}

		if len(repos) >= maxResults || resp.NextPage == 0 {
			break
		}

		opts.ListOptions.Page = resp.NextPage
	}

	return repos, nil
}
