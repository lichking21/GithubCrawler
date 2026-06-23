package run

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func GetGHToken() (string, error) {
	envPath := flag.String("env", ".env", "Path to .env")
	flag.Parse()

	if err := godotenv.Load(*envPath); err != nil {
		return "", fmt.Errorf("Failed to load: %q, %w", *envPath, err)
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return "", fmt.Errorf("There is no Github token")
	}

	return token, nil
}

func GetDBUrl() (string, error) {
	envPath := flag.String("env", ".env", "Path to .env")
	flag.Parse()

	if err := godotenv.Load(*envPath); err != nil {
		return "", fmt.Errorf("Failed to load: %q, %w", *envPath, err)
	}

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
