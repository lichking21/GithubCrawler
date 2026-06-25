package service

import (
	"fmt"

	"github.com/lichking21/GithubCrawler/internal/broker"
	"github.com/lichking21/GithubCrawler/internal/clients/ghclient"
	"github.com/lichking21/GithubCrawler/internal/clients/llm"
	pstorage "github.com/lichking21/GithubCrawler/internal/storage/psql"
	rstorage "github.com/lichking21/GithubCrawler/internal/storage/redis"
)

type Service struct {
	db     *pstorage.DbClient
	rabbit *broker.RabbitMqClient
	github *ghclient.GhClient
	redis  *rstorage.RedisClient
	llm    *llm.LLMClient
}

func NewService(dbUrl string, rabbitUrl string, ghToken string, redisUrl string, llmKey string) (*Service, error) {
	dbClient, err := pstorage.NewDbClient(dbUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to DB: {%w}", err)
	} else {
		fmt.Println("(DEBUG) >> Successfully connected to DB")
	}

	rabbitClient, err := broker.NewRabbitMqClient(rabbitUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize RabbitMq client: {%w}", err)
	} else {
		fmt.Println("(DEBUG) >> RabbitMq client was successfully initialize")
	}

	ghClient, err := ghclient.NewGhClient(ghToken)
	if err != nil {
		return nil, fmt.Errorf("failed to intialize GhClient: {%w}", err)
	} else {
		fmt.Println("(DEBUG) >> GhClient was successfully initialized")
	}

	redisClient, err := rstorage.NewRedisClient(redisUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Redis client: {%w}", err)
	} else {
		fmt.Println("(DEBUG) >> Redis client was successfully initialized")
	}

	llmClient, err := llm.NewLLMClient(llmKey)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Gemini client: {%w}", err)
	} else {
		fmt.Println("(DEBUG) >> Gemini client was successfully initialized")
	}

	return &Service{
		db:     dbClient,
		rabbit: rabbitClient,
		github: ghClient,
		redis:  redisClient,
		llm:    llmClient,
	}, nil
}
