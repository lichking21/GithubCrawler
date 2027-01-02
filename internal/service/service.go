package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/google/go-github/v88/github"
	"github.com/lichking21/GithubCrawler/internal/broker"
	"github.com/lichking21/GithubCrawler/internal/clients/ghclient"
	pstorage "github.com/lichking21/GithubCrawler/internal/storage/psql"
	"github.com/rabbitmq/amqp091-go"
)

func (s *Service) StartScrapping(ctx context.Context, maxResults int, filter ghclient.SearchFilter) error {
	repos, err := s.github.GetRepos(ctx, maxResults, filter)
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
		lang, err := s.github.GetRepoLang(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's language: {%v}\n", err)
			continue
		}
		stars_count := s.github.GetRepoStarsCount(*repo)
		forks_count := s.github.GetRepoForksCount(*repo)
		open_issues_count := s.github.GetRepoOpenIssuesCount(*repo)
		topics := s.github.GetRepoTopics(*repo)
		license := s.github.GetRepoLicense(*repo)
		archived := s.github.GetRepoIsArchived(*repo)
		fetched_at := time.Now().UTC()
		pushed_at, err := s.github.GetRepoPushedAt(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's pushed_at: {%v}\n", err)
		}
		updated_at, err := s.github.GetRepoUpdateAt(*repo)
		if err != nil {
			fmt.Printf("(WARN) >> Couldn't get project's updated_at: {%v}\n", err)
		}

		repoMap[url] = broker.RepoTask{
			URL:             url,
			Owner:           owner,
			Name:            name,
			Language:        lang,
			StarsCount:      stars_count,
			ForksCount:      forks_count,
			OpenIssuesCount: open_issues_count,
			Topics:          topics,
			License:         license,
			Archived:        archived,
			PushedAt:        pushed_at,
			UpdatedAt:       updated_at,
			FetchedAt:       fetched_at,
		}

		urls = append(urls, url)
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

			if err := s.redis.RemoveProjectUrl(ctx, url); err != nil {
				return err
			}

			continue
		}
		publishedCount++
	}

	fmt.Printf("(DEBUG) >> %d tasks were pushed to RabbitMQ\n", publishedCount)
	fmt.Printf("(DEBUG) >> %d new projects added\n", len(filteredUrls))
	fmt.Printf("(DEBUG) >> %d projects were successfully loaded\n", len(repos))

	return nil
}

func (s *Service) RunWorkers(ctx context.Context, numWorkers int) error {
	return runWorkers(ctx, numWorkers, s.ProceedRepo)
}

func runWorkers(ctx context.Context, numWorkers int, proceed func(context.Context, int, chan<- struct{}, <-chan struct{}) error) error {
	ctx, cancel := context.WithCancel(ctx)

	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()

	ready := make(chan struct{}, numWorkers)
	errCh := make(chan error, numWorkers)
	start := make(chan struct{})

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			if err := proceed(ctx, id, ready, start); err != nil {
				errCh <- err
				fmt.Printf("(ERROR) >> (worker %d) Stopped with error: {%v}", id, err)
			}
		}(i)
	}

	for i := 0; i < numWorkers; i++ {
		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-ready:
		}
	}

	close(start)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		// A worker error and completion can become ready at the same time.
		select {
		case err := <-errCh:
			return err
		default:
			return ctx.Err()
		}
	}
}

func (s *Service) ProceedRepo(ctx context.Context, workerID int, ready chan<- struct{}, start <-chan struct{}) error {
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
	ready <- struct{}{}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-start:
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Second):
			fmt.Printf("(DEBUG) >> Worker %d stopped: no tasks received for 15s\n", workerID)
			return nil
		case msg, ok := <-msgs:
			if !ok {
				if err := ctx.Err(); err != nil {
					return err
				}
				return fmt.Errorf("worker %d: message channel closed unexpectedly", workerID)
			}
			if err := s.ProcessRepoMessage(ctx, workerID, msg); err != nil {
				fmt.Printf("(ERROR) >> (worker %d) Failed to process message: {%v}\n", workerID, err)
			}
		}
	}
}

func (s *Service) ProcessRepoMessage(ctx context.Context, workerID int, msg amqp091.Delivery) error {
	var task broker.RepoTask

	if err := json.Unmarshal(msg.Body, &task); err != nil {
		fmt.Printf("(ERROR) >> (worker %d) Failed to parse encoded JSON: {%v}\n", workerID, err)
		msg.Nack(false, false)
		return err
	}
	fmt.Printf("(DEBUG) >> (worker %d) Processing project: %s/%s\n", workerID, task.Owner, task.Name)

	// Set up paramateres for exponential backoff
	b := backoff.NewExponentialBackOff()
	b.InitialInterval = 2 * time.Second
	b.Multiplier = 1.5
	b.RandomizationFactor = 0.5
	b.MaxInterval = 30 * time.Second
	b.MaxElapsedTime = 2 * time.Minute

	backoffWithCtx := backoff.WithContext(b, ctx)

	fmt.Printf("(DEBUG) >> (worker %d) Fetching README for %s/%s\n", workerID, task.Owner, task.Name)
	// Get README with backoff
	var repoReadme string
	err := backoff.Retry(func() error {
		var err error
		readmeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		repoReadme, err = s.github.GetRepoReadme(readmeCtx, task.Owner, task.Name)
		if err != nil {
			if s.CheckRateLimitError(err) {
				fmt.Printf("(WARN) >> (worker %d) GitHub rate limit hit for %s/%s README. Retrying...\n",
					workerID, task.Owner, task.Name)
				return err
			}
			return backoff.Permanent(err)
		}
		return nil
	}, backoffWithCtx)

	if err != nil {
		fmt.Printf("(WARN) >> (worker %d) Failed to get project %s/%s README: {%v}\n",
			workerID, task.Owner, task.Name, err)
		msg.Nack(false, ctx.Err() != nil)
		return err
	}
	b.Reset()

	fmt.Printf("(DEBUG) >> (worker %d) Summarizing README for %s/%s\n", workerID, task.Owner, task.Name)
	// Get summary with backoff
	var summary string
	err = backoff.Retry(func() error {
		var err error
		llmCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()

		summary, err = s.llm.SummarizeReadme(llmCtx, repoReadme, task.Name)
		if err != nil {
			if s.CheckRateLimitError(err) {
				fmt.Printf("(WARN) >> (worker %d) LLM hit rate limit for %s/%s. Retrying...\n",
					workerID, task.Owner, task.Name)
				return err
			}
			return backoff.Permanent(err)
		}
		return nil
	}, backoffWithCtx)

	if err != nil {
		fmt.Printf("(WARN) >> (worker %d) Failed to summarize project %s/%s README: {%v}\n",
			workerID, task.Owner, task.Name, err)
		msg.Nack(false, ctx.Err() != nil)
		return err
	}

	fmt.Printf("(DEBUG) >> (worker %d) Saving project %s/%s\n", workerID, task.Owner, task.Name)
	project := s.db.NewProject(
		task.URL, task.Name, summary, task.Language, task.StarsCount, task.ForksCount,
		task.OpenIssuesCount, task.Topics, task.License, task.Archived,
		task.PushedAt, task.UpdatedAt, task.FetchedAt,
	)
	err = backoff.Retry(func() error {
		dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return s.db.AddProject(dbCtx, project)
	}, backoff.WithContext(backoff.WithMaxRetries(b, 2), ctx))

	if err != nil {
		msg.Nack(false, ctx.Err() != nil)
		return err
	}

	msg.Ack(false)
	fmt.Printf("(DEBUG) >> (worker %d) Project %s/%s processed successfully\n", workerID, task.Owner, task.Name)
	return nil
}

func (s *Service) CheckRateLimitError(err error) bool {
	// Check github rate limit error
	var rateErr *github.RateLimitError
	var abuseErr *github.AbuseRateLimitError

	if errors.As(err, &rateErr) || errors.As(err, &abuseErr) {
		return true
	}

	// Check gemini rate limit error
	errStr := strings.ToLower(err.Error())
	if strings.Contains(errStr, "429") || strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "resource_exhausted") || strings.Contains(errStr, "quota exceeded") ||
		strings.Contains(errStr, "too many requests") {

		return true
	}

	return false
}

func (s *Service) NewTable(ctx context.Context) error {
	return s.db.CreateTable(ctx)
}
func (s *Service) GetProjects(ctx context.Context) error {
	return s.db.SelectProjects(ctx)
}
func (s *Service) DeleteProjects(ctx context.Context) error {
	if err := s.db.TruncateProjects(ctx); err != nil {
		return err
	}
	if err := s.redis.ClearProjects(ctx); err != nil {
		return err
	}

	return nil
}
func (s *Service) ExportProjects(ctx context.Context, exportFile string) error {
	return s.db.CopyProjects(ctx, exportFile)
}
func (s *Service) GetProjectsCount(ctx context.Context) (int, error) {
	return s.db.GetProjectsCount(ctx)
}
func (s *Service) FetchProjects(ctx context.Context) ([]pstorage.Project, error) {
	return s.db.FetchProjects(ctx)
}
