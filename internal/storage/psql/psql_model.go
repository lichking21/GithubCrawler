package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Project struct {
	Id              uint64     `postgresql:"id"`
	Url             string     `postgresql:"url"`
	Title           string     `postgresql:"title"`
	Summary         string     `postgresql:"summary"`
	Language        string     `postgresql:"language"`
	StarsCount      int        `postgresql:"stars_count"`
	ForksCount      int        `postgresql:"forks_count"`
	OpenIssuesCount int        `postgresql:"open_issues_count"`
	Topics          []string   `postgresql:"topics"`
	License         string     `postgresql:"license"`
	Archived        bool       `postgresql:"archived"`
	PushedAt        *time.Time `postgresql:"pushed_at"`
	UpdatedAt       *time.Time `postgresql:"updated_at"`
	FetchedAt       *time.Time `postgresql:"fetched_at"`
}

type DbClient struct {
	client *pgxpool.Pool
}

func NewDbClient(url string) (*DbClient, error) {
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return nil, fmt.Errorf("Failed to create new Pool: [%q]", err)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		return nil, err
	}

	return &DbClient{client: pool}, nil
}
