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
		log.Fatalf("(FATAL) >> Failed to load .env: [%s]", err)
	}

	dbUrl, err := run.GetDBUrl()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get DB url: [%s]", err)
	}
	rabbitUrl, err := run.GetRabbitUrl()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get RabbitMq url: [%s]", err)
	}
	ghToken, err := run.GetGHToken()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get token from .env: [%s]", err)
	}
	geminiKey, err := run.GetGeminiKey()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to get Gemini key from .env: [%s]", err)
	}
	redisUrl := "localhost:6379"

	s, err := service.NewService(dbUrl, rabbitUrl, ghToken, redisUrl, geminiKey)
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to create new service: [%s]", err)
	}

	topic := "cluster"
	maxResults := 25

	err = s.StartScrapping(ctx, topic, maxResults)
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to search for projects: [%s]", err)
	}
}
