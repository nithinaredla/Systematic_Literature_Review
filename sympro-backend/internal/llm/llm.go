package llm

import "context"

type Result struct {
	Suggestion string   `json:"suggestion"`
	Confidence float64  `json:"confidence"`
	Reasoning  string   `json:"reasoning"`
	Matches    []string `json:"matches"`
	Raw        any      `json:"raw"`
}

type Provider interface {
	Suggest(ctx context.Context, prompt string) (*Result, error)
}
