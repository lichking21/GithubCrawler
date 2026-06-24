package service

import (
	"context"
	"fmt"
)

func (s *Service) StartScrapping(ctx context.Context, topic string, maxResults int) error {
	repos, err := s.github.GetRepos(ctx, topic, maxResults)
	if err != nil {
		return err
	}

	urls := make([]string, 0, len(repos))
	for i, repo := range repos {
		url, err := s.github.GetUrl(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project - %s url: [%s]\n", *repo.Name, err)
			continue
		}

		isNew, err := s.redis.IsNewProject(ctx, url)
		if err != nil {
			fmt.Printf("(WARN) >> Failed to check if project - %s is new: [%s]\n", *repo.Name, err)
			continue
		}

		if isNew == true {
			fmt.Printf("%d) Project with url [%s] is new\n", i, url)
			urls = append(urls, url)
		}
	}

	fmt.Printf("(DEBUG) >> %d projects were successfully loaded\n", len(repos))
	return nil
}
