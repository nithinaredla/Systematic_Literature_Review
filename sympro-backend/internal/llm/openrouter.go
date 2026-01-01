package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Minimal OpenRouter-based provider (keeps name "Gemini" for compatibility)
type OpenRouter struct {
	apiKey string
	model  string
}

func NewOpenRouter(apiKey string) Provider {
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "google/gemini-2.0-flash-exp:free"
	}
	return &OpenRouter{apiKey: apiKey, model: model}
}

func (g *OpenRouter) Suggest(ctx context.Context, prompt string) (*Result, error) {
	// Build simple chat-completions body
	reqBody := map[string]any{
		"model": g.model,
		"messages": []map[string]any{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.0,
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	// HTTP error -> return safe undecided result (no panic)
	if resp.StatusCode >= 400 {
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  fmt.Sprintf("OpenRouter error: status %d: %s", resp.StatusCode, string(bodyBytes)),
			Raw:        string(bodyBytes),
		}, nil
	}

	// Parse top-level JSON into map for minimal extraction
	var m map[string]any
	if err := json.Unmarshal(bodyBytes, &m); err != nil {
		// not JSON -> return raw text
		text := string(bodyBytes)
		return &Result{Suggestion: "undecided", Confidence: 0, Reasoning: text, Raw: text}, nil
	}

	// Try the common shape: choices[0].message.content (string)
	var modelText string
	if choices, ok := m["choices"].([]any); ok && len(choices) > 0 {
		if c0, ok := choices[0].(map[string]any); ok {
			if msg, ok := c0["message"].(map[string]any); ok {
				// content can be string
				if content, ok := msg["content"].(string); ok && content != "" {
					modelText = content
				}
			}
			// fallback: choices[0].text
			if modelText == "" {
				if t, ok := c0["text"].(string); ok && t != "" {
					modelText = t
				}
			}
		}
	}

	// final fallback: find first long string anywhere
	if modelText == "" {
		modelText = findFirstString1(m)
	}

	if modelText == "" {
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  "no text found in OpenRouter response",
			Raw:        m,
		}, nil
	}

	// Try to parse the model output as JSON into Result
	var r Result
	if err := json.Unmarshal([]byte(modelText), &r); err != nil {
		// Not JSON — return undecided with raw model text
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  modelText,
			Raw:        m,
		}, nil
	}

	// ensure suggestion default
	if r.Suggestion == "" {
		r.Suggestion = "undecided"
	}
	return &r, nil
}

// tiny helper: recursively find first reasonably long string in response
func findFirstString1(v any) string {
	switch t := v.(type) {
	case string:
		if len(t) > 8 {
			return t
		}
		return ""
	case []any:
		for _, it := range t {
			if s := findFirstString1(it); s != "" {
				return s
			}
		}
	case map[string]any:
		for _, val := range t {
			if s := findFirstString1(val); s != "" {
				return s
			}
		}
	}
	return ""
}
