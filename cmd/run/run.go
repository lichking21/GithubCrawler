package run

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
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
	key := os.Getenv("GEMEINI_KEY")
	if key == "" {
		return "", fmt.Errorf("there is no GEMEINI_KEY")
	}

	return key, nil
}
