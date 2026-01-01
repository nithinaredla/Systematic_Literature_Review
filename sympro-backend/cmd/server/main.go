package main

import (
	"log"
	"net/http"
	"os"

	"sympro-backend/internal/auth"
	"sympro-backend/internal/db"
	"sympro-backend/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	if err := db.Connect(os.Getenv("MONGO_URI")); err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	auth.Init(os.Getenv("JWT_SECRET"))

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:9000"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/projects/upload", handlers.UploadProject)

	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Get("/api/projects/{id}/studies", handlers.ListStudies)
		r.Post("/api/studies/{id}/ai-suggest", handlers.AISuggest)
		r.Patch("/api/studies/{id}/decision", handlers.PatchDecision) // implement if missing
		r.Get("/api/projects/{id}/export", handlers.ExportProject)
	})

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
