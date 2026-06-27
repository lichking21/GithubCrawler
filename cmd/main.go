package main

import (
	"log"

	"github.com/lichking21/GithubCrawler/cmd/run"
)

func main() {
	err := run.ExecuteProgram()
	if err != nil {
		log.Fatalf("(FATAL) >> Failed to run program: %v", err)
	}
}
