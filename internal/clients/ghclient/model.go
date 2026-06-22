package ghclient

import (
	"fmt"

	"github.com/google/go-github/v88/github"
)

type GhClient struct {
	client *github.Client
}

func NewGhClient(token string) (*GhClient, error) {
	if token == "" {
		return nil, fmt.Errorf("Token can't be empty")
	}

	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return nil, fmt.Errorf("Failed to create github client: %q", err)
	}

	return &GhClient{client: client}, nil
}
