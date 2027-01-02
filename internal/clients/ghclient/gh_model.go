package ghclient

import (
	"time"

	"github.com/google/go-github/v88/github"
)

type GhClient struct {
	client *github.Client
}

type SearchFilter struct {
	Language        string
	MinStars        int
	License         string
	Topic           string
	IncludeArchived bool
	PushedAfter     *time.Time
}

func NewGhClient(token string) (*GhClient, error) {
	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return nil, err
	}

	return &GhClient{client: client}, nil
}
