package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lichking21/GithubCrawler/internal/broker"
)

func (s *Service) StartScrapping(ctx context.Context, topic string, maxResults int) error {
	repos, err := s.github.GetRepos(ctx, topic, maxResults)
	if err != nil {
		return fmt.Errorf("failed to get repositories from github: {%v}", err)
	}

	repoMap := make(map[string]broker.RepoTask, len(repos))
	urls := make([]string, 0, len(repos))
	for _, repo := range repos {
		url, err := s.github.GetUrl(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's url: {%v}\n", err)
			continue
		}
		urls = append(urls, url)

		owner, err := s.github.GetRepoOwner(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's owner: {%v}\n", err)
			continue
		}
		name, err := s.github.GetRepoName(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's name: {%v}\n", err)
			continue
		}

		repoMap[url] = broker.RepoTask{
			URL:   url,
			Owner: owner,
			Name:  name,
		}
	}

	filteredUrls, err := s.redis.FilterNewProjects(ctx, urls)
	if err != nil {
		return fmt.Errorf("couldn't filter new projects via redis: {%v}", err)
	}

	var publishedCount int
	for _, url := range filteredUrls {
		task := repoMap[url]
		err := s.rabbit.PublishTask(ctx, task)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't push to RabbitMq %s: {%v}", url, err)
			continue
		}
		publishedCount++
	}

	fmt.Printf("(DEBUG) >> %d tasks were pushed to RabbitMQ\n", publishedCount)
	fmt.Printf("(DEBUG) >> %d new projects added\n", len(filteredUrls))
	fmt.Printf("(DEBUG) >> %d projects were successfully loaded\n", len(repos))

	return nil
}

func (s *Service) ProceedRepo(ctx context.Context) error {
	msgs, err := s.rabbit.ConsumeTask(ctx)
	if err != nil {
		return fmt.Errorf("failed to start consuming tasks: {%w}", err)
	}
	fmt.Printf("(DEBUG) >> Consuming started. Waiting for tasks\n")

	for msg := range msgs {
		var task broker.RepoTask

		if err := json.Unmarshal(msg.Body, &task); err != nil {
			fmt.Printf("(ERROR) >> Failed to parse encoded JSON: {%v}\n", err)
			msg.Nack(false, false)
			continue
		}
		fmt.Printf("(DEBUG) >> Processing project: %s/%s\n", task.Owner, task.Name)

		repoReadme, err := s.github.GetRepoReadme(ctx, task.Owner, task.Name)
		if err != nil {
			fmt.Printf("(WARN) >> Failed to get project %s/%s README: {%v}\n", task.Owner, task.Name, err)
			msg.Nack(false, true)
			continue
		}

		summary, err := s.llm.SummarizeReadme(ctx, repoReadme, task.Name)
		if err != nil {
			fmt.Printf("(WARN) >> Failed to summarize project %s/%s README: {%v}\n", task.Owner, task.Name, err)
			time.Sleep(10 * time.Second)
			msg.Nack(false, true)
			continue
		}

		fmt.Printf("(DEBUG) >> %s/%s summarize: %s\n", task.Owner, task.Name, summary)

		msg.Ack(false)
	}

	return nil
}
