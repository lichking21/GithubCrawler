package service

import (
	"context"
	"fmt"
)

func (s *Service) StartScrapping(ctx context.Context, topic string, maxResults int) error {
	repos, err := s.github.GetRepos(ctx, topic, maxResults)
	if err != nil {
		return fmt.Errorf("Failed to load repositories: [%q]", err)
	}

	fmt.Printf("(DEBUG) >> %d repositories were successfully loaded\n", len(repos))
	return nil
}
