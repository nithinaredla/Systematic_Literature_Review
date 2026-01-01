package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type OpenAI struct {
	apiKey string
}

func NewOpenAI(apiKey string) Provider {
	return &OpenAI{apiKey: apiKey}
}

func (o *OpenAI) Suggest(ctx context.Context, prompt string) (*Result, error) {
	reqBody := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{"role": "system", "content": "You are an expert SLR assistant."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0,
	}

	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://api.openai.com/v1/chat/completions",
		bytes.NewBuffer(body),
	)
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var raw map[string]any
	json.NewDecoder(resp.Body).Decode(&raw)

	content := raw["choices"].([]any)[0].(map[string]any)["message"].(map[string]any)["content"].(string)

	var result Result
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		result = Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  content,
			Raw:        raw,
		}
	} else {
		result.Raw = raw
	}

	return &result, nil
}
