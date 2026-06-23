package service

import (
	"githib.com/lichking21/GithubCrawler/internal/broker"
	"githib.com/lichking21/GithubCrawler/internal/clients/ghclient"
	pstorage "githib.com/lichking21/GithubCrawler/internal/storage/psql"
	rstorage "githib.com/lichking21/GithubCrawler/internal/storage/redis"
)

type Service struct {
	db     *pstorage.DbClient
	redis  *rstorage.RedisClient
	rabbit *broker.RabbitMqClient
	github *ghclient.GhClient
}
