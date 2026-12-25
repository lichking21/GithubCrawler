package llm

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

func (lc *LLMClient) SummarizeReadme(ctx context.Context, repoReadme string, repoName string) (string, error) {
	prompt := fmt.Sprintf(
		"Summarize this project's readme - %s, highlight main features, max is 5 sentences: %s", repoName, repoReadme)

	parts := []*genai.Part{{Text: prompt}}

	response, err := lc.client.Models.GenerateContent(
		ctx,
		"gemini-3.1-flash-lite",
		[]*genai.Content{{Parts: parts}},
		nil)
	if err != nil {
		return "", err
	}

	content := response.Candidates[0].Content.Parts[0].Text

	return content, nil
}
