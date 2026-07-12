package run

import (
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
	redisUrl := "localhost:6379"

	s, err := service.NewService(dbUrl, rabbitUrl, ghToken, redisUrl, geminiKey)
	if err != nil {
		return fmt.Errorf("failed to create new service: {%v}", err)
	}

	err = web.StartServer(s, *webPort)
	if err != nil {
		return fmt.Errorf("failed to run web server: {%v}", err)
	}

	return nil
}
