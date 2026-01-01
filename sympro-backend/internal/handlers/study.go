package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"sympro-backend/internal/db"
	"sympro-backend/internal/llm"
	"sympro-backend/internal/models"
	"sympro-backend/internal/utils"

	"github.com/go-chi/chi/v5"
)

func AISuggest(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var study models.Study
	db.Col("studies").FindOne(context.Background(), map[string]string{"studyId": id}).Decode(&study)

	var project models.Project
	db.Col("projects").FindOne(context.Background(), map[string]string{"projectId": study.ProjectID}).Decode(&project)

	apiKey, err := utils.Decrypt(project.LLMKeyEnc, []byte(os.Getenv("MASTER_KEY")))
	if err != nil {
		http.Error(w, "Failed to decrypt LLM key", 500)
		return
	}

	provider := llm.NewProvider(project.LLMProvider, apiKey)
	prompt := utils.BuildPrompt(project.Protocol, study.Title, study.Abstract)

	result, err := provider.Suggest(r.Context(), prompt)
	if err != nil {
		http.Error(w, "LLM failed: "+err.Error(), 500)
		return
	}

	_, err = db.Col("studies").UpdateOne(context.Background(),
		map[string]string{"studyId": id},
		map[string]interface{}{"$set": map[string]interface{}{
			"aiSuggestion":   result.Suggestion,
			"aiConfidence":   result.Confidence,
			"aiReason":       result.Reasoning,
			"aiJsonResponse": result.Raw,
		}},
	)

	json.NewEncoder(w).Encode(result)
}

func PatchDecision(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Decision string `json:"decision"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	_, err := db.Col("studies").UpdateOne(context.Background(), map[string]string{"studyId": id}, map[string]interface{}{"$set": map[string]interface{}{"decision": body.Decision}})
	if err != nil {
		http.Error(w, "db", 500)
		return
	}
	w.WriteHeader(204)
}
