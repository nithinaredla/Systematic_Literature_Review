package llm

import "strings"

func NewProvider(provider string, apiKey string) Provider {
	switch strings.ToLower(provider) {
	case "gemini":
		return NewGemini(apiKey)
	case "openai":
		return NewOpenAI(apiKey)
	case "groq":
		return NewGroq(apiKey)
	case "openrouter":
		return NewOpenRouter(apiKey)
	default:
		return NewOpenRouter(apiKey) // safe fallback
	}
}
