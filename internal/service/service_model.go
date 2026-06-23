package service

import (
	"fmt"

	"github.com/lichking21/GithubCrawler/internal/broker"
	"github.com/lichking21/GithubCrawler/internal/clients/ghclient"
	pstorage "github.com/lichking21/GithubCrawler/internal/storage/psql"
	rstorage "github.com/lichking21/GithubCrawler/internal/storage/redis"
)

type Service struct {
	db     *pstorage.DbClient
	rabbit *broker.RabbitMqClient
	github *ghclient.GhClient
	redis  *rstorage.RedisClient
}

func NewService(dbUrl string, rabbitUrl string, ghToken string, redisUrl string) (*Service, error) {
	dbClient, err := pstorage.NewDbClient(dbUrl)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to DB: [%q]", err)
	} else {
		fmt.Println("(DEBUG) >> Successfully connected to DB")
	}

	rabbitClient, err := broker.NewRabbitMqClient(rabbitUrl)
	if err != nil {
		return nil, fmt.Errorf("Failed to initialize RabbitMq client: [%q]", err)
	} else {
		fmt.Println("(DEBUG) >> RabbitMq client was successfully initialize")
	}

	ghClient, err := ghclient.NewGhClient(ghToken)
	if err != nil {
		return nil, fmt.Errorf("Failed to intialize GhClient: [%q]", err)
	} else {
		fmt.Println("(DEBUG) >> GhClient was successfully initialized")
	}

	redisClient, err := rstorage.NewRedisClient(redisUrl)
	if err != nil {
		return nil, fmt.Errorf("Failed to initialize Redis client: [%q]", err)
	} else {
		fmt.Println("(DEBUG) >> Redis client was successfully initialize")
	}

	return &Service{
		db:     dbClient,
		rabbit: rabbitClient,
		github: ghClient,
		redis:  redisClient,
	}, nil
}
