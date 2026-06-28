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

func (s *Service) ProceedRepo(ctx context.Context, workerID int) error {
	// Personal channel for each worker
	ch, err := s.rabbit.NewChannel()
	if err != nil {
		return fmt.Errorf("worker %d: failed to open channel: {%w}", workerID, err)
	}
	defer ch.Close()

	// QoS - sets limit, so worker will take only 1 job at once
	err = ch.Qos(1, 0, false)
	if err != nil {
		return fmt.Errorf("worker %d: failed to set Qos: {%w}", workerID, err)
	}

	msgs, err := ch.ConsumeWithContext(
		ctx,
		"repos_queue",
		fmt.Sprintf("worker-%d", workerID),
		false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("worker %d: failed to start consuming: {%w}", workerID, err)
	}
	fmt.Printf("(DEBUG) >> Worker %d started. Waiting for tasks....\n", workerID)

	for msg := range msgs {
		var task broker.RepoTask

		if err := json.Unmarshal(msg.Body, &task); err != nil {
			fmt.Printf("(ERROR) >> (worker %d) Failed to parse encoded JSON: {%v}\n", workerID, err)
			msg.Nack(false, false)
			continue
		}
		fmt.Printf("(DEBUG) >> (worker %d) Processing project: %s/%s\n", workerID, task.Owner, task.Name)

		repoReadme, err := s.github.GetRepoReadme(ctx, task.Owner, task.Name)
		if err != nil {
			fmt.Printf("(WARN) >> (worker %d) Failed to get project %s/%s README: {%v}\n", workerID, task.Owner, task.Name, err)
			msg.Nack(false, true)
			continue
		}

		summary, err := s.llm.SummarizeReadme(ctx, repoReadme, task.Name)
		if err != nil {
			fmt.Printf("(WARN) >> (worker %d) Failed to summarize project %s/%s README: {%v}\n", workerID, task.Owner, task.Name, err)
			time.Sleep(10 * time.Second)
			msg.Nack(false, true)
			continue
		}

		project := s.db.NewProject(task.URL, task.Name, summary)
		err = s.db.AddProject(ctx, project)
		if err != nil {
			return fmt.Errorf("(ERROR) >> (worker %d) Failed to add project %s to table: {%w}",
				workerID, task.Name, err)
		}

		msg.Ack(false)
	}

	return nil
}

func (s *Service) NewTable(ctx context.Context) error {
	return s.db.CreateTable(ctx)
}

func (s *Service) SelectProjects(ctx context.Context) error {
	return s.db.GetProject(ctx)
}
