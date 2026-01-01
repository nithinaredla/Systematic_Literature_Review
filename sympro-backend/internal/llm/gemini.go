package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// Gemini REST client (no external SDK). Uses x-goog-api-key header.
type Gemini struct {
	apiKey string
	model  string
}

func NewGemini(apiKey string) Provider {
	// Choose model you have access to: "gemini-2.5-flash" or another
	return &Gemini{apiKey: apiKey, model: "gemini-2.5-flash"}
}

func (g *Gemini) Suggest(ctx context.Context, prompt string) (*Result, error) {
	// Build request payload (correct schema: generationConfig)
	payload := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature":     0.0,
			"maxOutputTokens": 4096, // increase if you still see truncation
		},
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call gemini: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	bodyStr := string(bodyBytes)

	// If non-2xx, return safe undecided with body as Raw
	if resp.StatusCode >= 400 {
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  fmt.Sprintf("Gemini error: status %d: %s", resp.StatusCode, bodyStr),
			Raw:        bodyStr,
		}, nil
	}

	// Parse response JSON into a map for safe traversal
	var raw map[string]any
	if err := json.Unmarshal(bodyBytes, &raw); err != nil {
		// Could not parse JSON - return raw
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  bodyStr,
			Raw:        bodyStr,
		}, nil
	}

	// Debug: keep while tuning (remove in production)
	log.Println("Gemini raw response:", bodyStr)

	// Try to find the assistant text in common shapes
	text, found := extractTextFromGeminiResponse(raw)
	if !found || text == "" {
		// fallback: find any big string in response
		if s := findFirstString(raw); s != "" {
			text = s
		} else {
			// Nothing useful
			return &Result{
				Suggestion: "undecided",
				Confidence: 0,
				Reasoning:  "No text found in Gemini response",
				Raw:        raw,
			}, nil
		}
	}

	// Detect finishReason if present (e.g., MAX_TOKENS)
	// try to read candidates[0].finishReason
	if fr, ok := readFinishReason(raw); ok && fr == "MAX_TOKENS" {
		// annotate raw to keep info for debugging
		raw["__finishReason"] = fr
	}

	// Clean typical markdown fences like ```json ... ```
	cleaned := cleanLLMJSON(text)

	// Try unmarshalling cleaned string into Result
	var res Result
	if jerr := json.Unmarshal([]byte(cleaned), &res); jerr != nil {
		// Not valid JSON — return fallback with raw text in Reasoning and the parsed response as Raw
		return &Result{
			Suggestion: "undecided",
			Confidence: 0,
			Reasoning:  cleaned,
			Raw:        raw,
		}, nil
	}

	// Ensure defaults
	if res.Suggestion == "" {
		res.Suggestion = "undecided"
	}
	return &res, nil
}

// Helpers --------------------------------------------------

// extractTextFromGeminiResponse tries common places for the assistant text
func extractTextFromGeminiResponse(m map[string]any) (string, bool) {
	// 1) candidates -> [0].content.parts[0].text
	if cands, ok := m["candidates"].([]any); ok && len(cands) > 0 {
		if first, ok := cands[0].(map[string]any); ok {
			// check finishReason presence but ignore here
			if content, ok := first["content"].(map[string]any); ok {
				// parts -> [{ "text": "..." }]
				if parts, ok := content["parts"].([]any); ok && len(parts) > 0 {
					if p0, ok := parts[0].(map[string]any); ok {
						if txt, ok := p0["text"].(string); ok {
							return txt, true
						}
					}
				}
				// maybe content is map with "text" key directly
				if txt, ok := content["text"].(string); ok {
					return txt, true
				}
			}
			// candidate.content could be []any
			if contentArr, ok := first["content"].([]any); ok && len(contentArr) > 0 {
				if it, ok := contentArr[0].(map[string]any); ok {
					if txt, ok := it["text"].(string); ok {
						return txt, true
					}
				}
			}
		}
	}

	// 2) outputs -> [0].output_text or outputs[0].content.parts[0].text
	if outputs, ok := m["outputs"].([]any); ok && len(outputs) > 0 {
		if o0, ok := outputs[0].(map[string]any); ok {
			if txt, ok := o0["output_text"].(string); ok {
				return txt, true
			}
			if content, ok := o0["content"].(map[string]any); ok {
				if parts, ok := content["parts"].([]any); ok && len(parts) > 0 {
					if p0, ok := parts[0].(map[string]any); ok {
						if txt, ok := p0["text"].(string); ok {
							return txt, true
						}
					}
				}
			}
		}
	}

	// 3) recursively inspect candidates for "text"
	if candsAlt, ok := m["candidates"].([]any); ok {
		for _, cand := range candsAlt {
			if cm, ok := cand.(map[string]any); ok {
				if content, ok := cm["content"].(map[string]any); ok {
					if txt, ok := content["text"].(string); ok {
						return txt, true
					}
				}
			}
		}
	}

	return "", false
}

// findFirstString walks the response to return a plausible long string
func findFirstString(v any) string {
	switch t := v.(type) {
	case string:
		if len(t) > 8 {
			return t
		}
		return ""
	case []any:
		for _, it := range t {
			if s := findFirstString(it); s != "" {
				return s
			}
		}
	case map[string]any:
		for _, val := range t {
			if s := findFirstString(val); s != "" {
				return s
			}
		}
	}
	return ""
}

// cleanLLMJSON removes code fences and surrounding noise
func cleanLLMJSON(s string) string {
	if s == "" {
		return s
	}
	s = strings.TrimSpace(s)
	// remove leading ```json or ``` or ```text fences
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	// remove trailing fences
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	} else if strings.HasSuffix(s, "```text") {
		s = strings.TrimSuffix(s, "```text")
	}
	// trim again
	return strings.TrimSpace(s)
}

// readFinishReason returns finishReason if present on candidates[0]
func readFinishReason(m map[string]any) (string, bool) {
	if cands, ok := m["candidates"].([]any); ok && len(cands) > 0 {
		if first, ok := cands[0].(map[string]any); ok {
			if fr, ok := first["finishReason"].(string); ok {
				return fr, true
			}
		}
	}
	return "", false
}
