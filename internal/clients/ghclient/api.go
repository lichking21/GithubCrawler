package ghclient

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v88/github"
)

func (gh *GhClient) GetRepos(ctx context.Context, topic string, maxResults int) ([]*github.Repository, error) {
	if gh.client == nil {
		return nil, fmt.Errorf("GitHub client is not initialized")
	}

	query := fmt.Sprintf("%s in:name", topic)
	opts := &github.SearchOptions{
		Sort:        "stars",
		Order:       "desc",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	repos := make([]*github.Repository, 0, maxResults)

	for {
		res, resp, err := gh.client.Search.Repositories(ctx, query, opts)
		if err != nil {
			return nil, err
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

func (gh *GhClient) GetUrl(repo github.Repository) (string, error) {
	url := repo.GetHTMLURL()
	if url == "" {
		return "", fmt.Errorf("project url is empty")
	}

	return url, nil
}

func (gh *GhClient) GetRepoOwner(repo github.Repository) (string, error) {
	owner := repo.GetOwner().GetLogin()
	if owner == "" {
		return "", fmt.Errorf("project owner login is empty")
	}

	return owner, nil
}

func (gh *GhClient) GetRepoName(repo github.Repository) (string, error) {
	name := repo.GetName()
	if name == "" {
		return "", fmt.Errorf("project name is empty")
	}

	return name, nil
}

func (gh *GhClient) GetRepoReadme(ctx context.Context, repoOwner string, repoName string) (string, error) {
	readme, _, err := gh.client.Repositories.GetReadme(ctx, repoOwner, repoName, nil)
	if err != nil {
		return "", err
	}

	content, err := readme.GetContent()
	if err != nil {
		return "", err
	}

	return content, nil
}

func (gh *GhClient) GetRepoLang(repo github.Repository) (string, error) {
	lang := repo.GetLanguage()
	if lang == "" {
		return "Failed to detect language", nil
	}

	return lang, nil
}

func (gh *GhClient) GetRepoStarsCount(repo github.Repository) (int, error) {
	stars_count := repo.GetStargazersCount()
	if stars_count == -1 {
		return -1, fmt.Errorf("Failed to get stars count")
	}

	return stars_count, nil
}

func (gh *GhClient) GetRepoForksCount(repo github.Repository) (int, error) {
	forks_count := repo.GetForksCount()
	if forks_count == -1 {
		return -1, fmt.Errorf("Failed to get forks count")
	}

	return forks_count, nil
}

func (gh *GhClient) GetRepoOpenIssuesCount(repo github.Repository) (int, error) {
	issues_count := repo.GetOpenIssues()
	if issues_count == -1 {
		return -1, fmt.Errorf("Failed to get opened issues count")
	}

	return issues_count, nil
}

// Last repo commit, to search active projects
func (gh *GhClient) GetRepoPushedAt(repo github.Repository) (time.Time, error) {
	pushed_at := repo.GetPushedAt()
	if pushed_at.IsZero() {
		return time.Time{}, fmt.Errorf("Failed to get pushed_at value")
	}

	return pushed_at.Time, nil
}

// Any last repo modification
func (gh *GhClient) GetRepoUpdateAt(repo github.Repository) (time.Time, error) {
	update_at := repo.GetUpdatedAt()
	if update_at.IsZero() {
		return time.Time{}, fmt.Errorf("Failed to get update_at value")
	}

	return update_at.Time, nil
}

func (gh *GhClient) GetRepoLicense(repo github.Repository) (string, error) {
	license := repo.GetLicense().String()
	if license == "" {
		return "There is no license", nil
	}

	return license, nil
}

func (gh *GhClient) GetRepoIsArchived(repo github.Repository) bool {
	archived := repo.GetArchived()

	return archived
}
