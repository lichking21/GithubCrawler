package ghclient

import (
	"github.com/google/go-github/v88/github"
)

type GhClient struct {
	client *github.Client
}

func NewGhClient(token string) (*GhClient, error) {
	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return nil, err
	}

	return &GhClient{client: client}, nil
}
