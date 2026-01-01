package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"sympro-backend/internal/db"
	"sympro-backend/internal/models"
)

func ListStudies(w http.ResponseWriter, r *http.Request) {
	projID := chi.URLParam(r, "id")
	decision := r.URL.Query().Get("decision") // undecided|included|excluded or empty
	filter := map[string]interface{}{"projectId": projID}
	if decision != "" {
		filter["decision"] = decision
	}
	cur, err := db.Col("studies").Find(context.Background(), filter)
	if err != nil {
		http.Error(w, "db error", 500); return
	}
	var out []models.Study
	if err := cur.All(context.Background(), &out); err != nil {
		http.Error(w, "db error", 500); return
	}
	json.NewEncoder(w).Encode(out)
}
