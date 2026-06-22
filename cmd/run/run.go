package run

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func ParseEnv() (string, error) {
	envPath := flag.String("env", "../.env", "Path to .env")
	flag.Parse()

	if err := godotenv.Load(*envPath); err != nil {
		return "", fmt.Errorf("(FATAL) >> Failed to load: %q, %w", *envPath, err)
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return "", fmt.Errorf("(FATAL) >> There is no Github token")
	}

	return token, nil
}
