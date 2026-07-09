package run

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sync"

	"github.com/joho/godotenv"
	"github.com/lichking21/GithubCrawler/internal/service"
)

func LoadEnv() error {
	envPath := flag.String("env", ".env", "Path to .env")
	flag.Parse()

	if err := godotenv.Load(*envPath); err != nil {
		return fmt.Errorf("Failed to load: %s, %w", *envPath, err)
	}
	return nil
}

func GetGHToken() (string, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return "", fmt.Errorf("There is no Github token")
	}

	return token, nil
}

func GetDBUrl() (string, error) {
	user := os.Getenv("DB_USER")
	if user == "" {
		return "", fmt.Errorf("There is no DB_USER")
	}

	pass := os.Getenv("DB_PASS")
	if pass == "" {
		return "", fmt.Errorf("There is no DB_PASS")
	}

	name := os.Getenv("DB_NAME")
	if name == "" {
		return "", fmt.Errorf("There is no DB_NAME")
	}

	url := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s", user, pass, name)
	if url == "" {
		return "", fmt.Errorf("Failed to create DB url string")
	}

	return url, nil
}

func GetRabbitUrl() (string, error) {
	user := os.Getenv("RABBIT_USER")
	if user == "" {
		return "", fmt.Errorf("There is no RABBIT_USER")
	}

	pass := os.Getenv("RABBIT_PASS")
	if pass == "" {
		return "", fmt.Errorf("There is no RABBIT_PASS")
	}

	url := fmt.Sprintf("amqp://%s:%s@localhost:5672/", user, pass)
	if url == "" {
		return "", fmt.Errorf("Failed to create RabbitMq connection string")
	}

	return url, nil
}

func GetGeminiKey() (string, error) {
	key := os.Getenv("GEMINI_KEY")
	if key == "" {
		return "", fmt.Errorf("there is no GEMINI_KEY")
	}

	return key, nil
}

func RunWorker(s *service.Service, ctx context.Context, numWorkers int) error {
	var wg sync.WaitGroup
	ready := make(chan struct{}, numWorkers)
	start := make(chan struct{})

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			err := s.ProceedRepo(ctx, id, ready, start)
			if err != nil {
				fmt.Printf("(ERROR) >> (worker %d) Stopped with error: {%v}", id, err)
			}
		}(i)
	}

	for i := 0; i < numWorkers; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ready:
		}
	}

	close(start)
	wg.Wait()

	return nil
}

func ExecuteProgram() error {
	fmt.Println("GithubCrawler started")
	ctx := context.Background()

	if err := LoadEnv(); err != nil {
		return fmt.Errorf("(FATAL) >> Failed to load .env: [%s]", err)
	}

	// Prepare all services
	dbUrl, err := GetDBUrl()
	if err != nil {
		return fmt.Errorf("failed to get DB url: [%s]", err)
	}
	rabbitUrl, err := GetRabbitUrl()
	if err != nil {
		return fmt.Errorf("failed to get RabbitMq url: [%s]", err)
	}
	ghToken, err := GetGHToken()
	if err != nil {
		return fmt.Errorf("failed to get token from .env: [%s]", err)
	}
	geminiKey, err := GetGeminiKey()
	if err != nil {
		return fmt.Errorf("failed to get Gemini key from .env: [%s]", err)
	}
	redisUrl := "localhost:6379"

	s, err := service.NewService(dbUrl, rabbitUrl, ghToken, redisUrl, geminiKey)
	if err != nil {
		return fmt.Errorf("failed to create new service: {%s}", err)
	}

	// Set up program settings
	topic := "cluster"
	maxResults := 3

	err = s.NewTable(ctx)
	if err != nil {
		return fmt.Errorf("failed to create new table: {%v}", err)
	}

	err = s.StartScrapping(ctx, topic, maxResults)
	if err != nil {
		return fmt.Errorf("failed to search for projects: {%v}", err)
	}

	// Main part
	err = RunWorker(s, ctx, 3)
	if err != nil {
		return fmt.Errorf("failed to run workers: {%v}", err)
	}

	err = s.SelectProjects(ctx)
	if err != nil {
		return fmt.Errorf("failed to select projects: {%v}", err)
	}

	return nil
}
