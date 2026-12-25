package llm

import (
	"context"

	"google.golang.org/genai"
)

type LLMClient struct {
	client *genai.Client
}

func NewLLMClient(key string) (*LLMClient, error) {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: key})
	if err != nil {
		return nil, err
	}

	return &LLMClient{client: client}, nil
}
