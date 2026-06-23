package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Project struct {
	Id      uint64 `postgresql:"id"`
	Url     string `postgresql:"url"`
	Title   string `postgresql:"title"`
	Summary string `postgresql:"summary"`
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
