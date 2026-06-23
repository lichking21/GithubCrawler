package main

import (
	"context"
	"fmt"
	"log"

	"github.com/lichking21/GithubCrawler/cmd/run"
	"github.com/lichking21/GithubCrawler/internal/service"
)

func main() {
	fmt.Println("GithubCrawler started")
	ctx := context.Background()

	if err := run.LoadEnv(); err != nil {
		log.Fatalf("(FATAL) >> Failed to load .env: [%q]")
	}

	dbUrl, err := run.GetDBUrl()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get DB url: [%q]", err)
	}
	rabbitUrl, err := run.GetRabbitUrl()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get RabbitMq url: [%q]", err)
	}
	ghToken, err := run.GetGHToken()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get token from .env: [%q]", err)
	}
	redisUrl := "localhost:6379"

	s, err := service.NewService(dbUrl, rabbitUrl, ghToken, redisUrl)
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to create new service: [%q]", err)
	}

	topic := "cluster"
	maxResults := 100

	s.StartScrapping(ctx, topic, maxResults)
}
