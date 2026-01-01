package utils

import (
	"encoding/json"
	"strings"
)

func BuildPrompt(protocol map[string]interface{}, title string, abstract string) string {
	var b strings.Builder
	b.WriteString("You are an expert systematic literature review assistant.\n\nPROJECT PROTOCOL:\n")
	if protocol != nil {
		for _, k := range sortKeys(protocol) {
			v := protocol[k]
			b.WriteString(k + ": " + toStr(v) + "\n")
		}
	}
	b.WriteString("\nSTUDY:\n")
	b.WriteString("Title: " + title + "\n")
	b.WriteString("Abstract: " + abstract + "\n\n")

	// Strict JSON-only instruction block (very important)
	b.WriteString("TASK: Determine if this study should be INCLUDED or EXCLUDED based on the protocol.\n")
	b.WriteString("CRITICAL INSTRUCTIONS (READ CAREFULLY):\n")
	b.WriteString("- Respond ONLY with a single VALID JSON object and NOTHING else.\n")
	b.WriteString("- Do NOT include markdown, code fences (```), explanations, or any text outside the JSON.\n")
	b.WriteString("- The JSON must be exactly the schema shown and must be valid JSON.\n\n")
	b.WriteString("JSON SCHEMA (exact):\n")
	b.WriteString(`{"suggestion":"include"|"exclude"|"undecided","confidence":0.0-1.0,"reasoning":"2-3 sentence rationale","matches":["criterion1","criterion2"]}` + "\n\n")
	b.WriteString("Respond now with the JSON only.\n")

	return b.String()
}

func toStr(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func sortKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
