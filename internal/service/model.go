package service

import (
	"githib.com/lichking21/GithubCrawler/internal/broker"
	"githib.com/lichking21/GithubCrawler/internal/clients/ghclient"
	storage "githib.com/lichking21/GithubCrawler/internal/storage/psql"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	db     *storage.DbClient
	redis  *redis.Client
	rabbit *broker.RabbitMqClient
	github *ghclient.GhClient
}
