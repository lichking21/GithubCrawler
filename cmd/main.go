package main

import (
	"context"
	"fmt"
	"log"

	"githib.com/lichking21/GithubCrawler/cmd/run"
	"githib.com/lichking21/GithubCrawler/internal/clients/ghclient"
)

func main() {
	fmt.Println("GithubCrawler started")

	token, err := run.ParseEnv()
	if err != nil {
		log.Fatal("(FATAL) >> Failed to parse .env: ", err)
		return
	}

	ctx := context.Background()

	client, err := ghclient.NewGhClient(token)
	if err != nil {
		log.Fatal("(FATAL) >> Failed to intialize GhClient: ", err)
		return
	}

	topic := "cluster"
	maxResults := 50

	repos, err := ghclient.GetRepos(client, ctx, topic, maxResults)
	if err != nil {
		log.Fatal("(ERROR) >> Failed to find repositories: ", err)
		return
	}
	if len(repos) == 0 {
		log.Fatal("(WARN) >> No repositories found with topic: ", topic)
		return
	}

	for i, repo := range repos {
		fmt.Printf("%d.%s\n", i, repo)
	}
}
