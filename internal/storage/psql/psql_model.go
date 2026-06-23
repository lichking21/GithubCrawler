package storage

import "github.com/jackc/pgx/v5/pgxpool"

type Project struct {
	Id      uint64 `postgresql:"id"`
	Url     string `postgresql:"url"`
	Title   string `postgresql:"title"`
	Summary string `postgresql:"summary"`
}

type DbClient struct {
	client *pgxpool.Pool
}

func NewDbClient(pool *pgxpool.Pool) *DbClient {
	return &DbClient{client: pool}
}
