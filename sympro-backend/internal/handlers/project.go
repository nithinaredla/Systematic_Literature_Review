package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"sympro-backend/internal/db"
	"sympro-backend/internal/models"
	"sympro-backend/internal/utils"

	"github.com/google/uuid"
)

func UploadProject(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(32 << 20)

	protocolFile, _, _ := r.FormFile("protocol")
	studiesFile, _, _ := r.FormFile("studies")

	protocolRows, _ := utils.ParseExcel(protocolFile)
	studiesRows, _ := utils.ParseExcel(studiesFile)
	protocol := make(map[string]interface{})
	for k, v := range protocolRows[0] {
		protocol[k] = v
	}

	llmKeyEnc, _ := utils.Encrypt(r.FormValue("llmApiKey"), []byte(os.Getenv("MASTER_KEY")))

	project := models.Project{
		ProjectID:    uuid.NewString(),
		Name:         r.FormValue("name"),
		Description:  r.FormValue("description"),
		LLMProvider:  r.FormValue("llmProvider"),
		LLMKeyEnc:    llmKeyEnc,
		Protocol:     protocol,
		TotalStudies: len(studiesRows),
		CreatedAt:    time.Now(),
	}

	db.Col("projects").InsertOne(context.Background(), project)

	for _, s := range studiesRows {
		db.Col("studies").InsertOne(context.Background(), models.Study{
			StudyID:     uuid.NewString(),
			ProjectID:   project.ProjectID,
			ID:          s["ID"],
			Title:       s["Title"],
			Author:      s["Author"],
			Abstract:    s["Abstract"],
			ArticleType: s["Article type"],
			Decision:    "undecided",
		})
	}

	json.NewEncoder(w).Encode(project)
}
