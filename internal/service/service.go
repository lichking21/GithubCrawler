package service

import (
	"context"
	"fmt"
)

func (s *Service) StartScrapping(ctx context.Context, topic string, maxResults int) error {
	repos, err := s.github.GetRepos(ctx, topic, maxResults)
	if err != nil {
		return fmt.Errorf("failed to get repositories from github: {%w}", err)
	}

	urls := make([]string, 0, len(repos))
	for _, repo := range repos {
		url, err := s.github.GetUrl(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project - %s url: {%s}\n", repo.GetName(), err)
			continue
		}
		urls = append(urls, url)
	}

	filteredUrls, err := s.redis.FilterNewProjects(ctx, urls)
	if err != nil {
		return fmt.Errorf("couldn't filter new projects via redis: {%w}", err)
	}

	var publishedCount int
	for _, url := range filteredUrls {
		err := s.rabbit.PublishTask(ctx, url)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't push to RabbitMq %s: {%s}", url, err)
			continue
		}
		publishedCount++
	}

	fmt.Printf("(DEBUG) >> %d tasks were pushed to RabbitMQ\n", publishedCount)
	fmt.Printf("(DEBUG) >> %d new projects added\n", len(filteredUrls))
	fmt.Printf("(DEBUG) >> %d projects were successfully loaded\n", len(repos))

	return nil
}
