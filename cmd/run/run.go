package run

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/lichking21/GithubCrawler/internal/service"
	"github.com/lichking21/GithubCrawler/internal/web"
)

var (
	envPath = flag.String("env", ".env", "Path to .env")
	webPort = flag.String("port", ":8080", "Port to serve web interface on")
)

func LoadEnv() error {
	flag.Parse()

	if err := godotenv.Load(*envPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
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
	host := getEnvOrDefault("DB_HOST", "localhost")
	port := getEnvOrDefault("DB_PORT", "5432")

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

	url := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, name)
	if url == "" {
		return "", fmt.Errorf("Failed to create DB url string")
	}

	return url, nil
}

func GetRabbitUrl() (string, error) {
	host := getEnvOrDefault("RABBIT_HOST", "localhost")
	port := getEnvOrDefault("RABBIT_PORT", "5672")

	user := os.Getenv("RABBIT_USER")
	if user == "" {
		return "", fmt.Errorf("There is no RABBIT_USER")
	}

	pass := os.Getenv("RABBIT_PASS")
	if pass == "" {
		return "", fmt.Errorf("There is no RABBIT_PASS")
	}

	url := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, pass, host, port)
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

func GetRedisUrl() string {
	host := getEnvOrDefault("REDIS_HOST", "localhost")
	port := getEnvOrDefault("REDIS_PORT", "6379")

	return fmt.Sprintf("%s:%s", host, port)
}

func getEnvOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func ExecuteProgram() error {
	fmt.Println("GithubCrawler started")

	if err := LoadEnv(); err != nil {
		return fmt.Errorf("(FATAL) >> Failed to load .env: [%s]", err)
	}

	// Prepare all services
	dbUrl, err := GetDBUrl()
	if err != nil {
		return fmt.Errorf("failed to get DB url: [%v]", err)
	}
	rabbitUrl, err := GetRabbitUrl()
	if err != nil {
		return fmt.Errorf("failed to get RabbitMq url: [%v]", err)
	}
	ghToken, err := GetGHToken()
	if err != nil {
		return fmt.Errorf("failed to get token from .env: [%v]", err)
	}
	geminiKey, err := GetGeminiKey()
	if err != nil {
		return fmt.Errorf("failed to get Gemini key from .env: [%v]", err)
	}
	redisUrl := GetRedisUrl()

	s, err := service.NewService(dbUrl, rabbitUrl, ghToken, redisUrl, geminiKey)
	if err != nil {
		return fmt.Errorf("failed to create new service: {%v}", err)
	}

	err = s.NewTable(context.Background())
	if err != nil {
		return fmt.Errorf("failed to create new table: {%v}", err)
	}

	err = web.StartServer(s, *webPort)
	if err != nil {
		return fmt.Errorf("failed to run web server: {%v}", err)
	}

	return nil
}
