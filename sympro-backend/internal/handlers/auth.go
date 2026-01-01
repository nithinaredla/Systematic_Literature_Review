package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"sympro-backend/internal/auth"
	"sympro-backend/internal/db"
	"sympro-backend/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type creds struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var c creds
	_ = json.NewDecoder(r.Body).Decode(&c)
	if c.Email == "" || c.Password == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}
	hashed, _ := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	user := models.User{
		ID:       uuid.NewString(),
		Email:    c.Email,
		Password: string(hashed),
	}
	_, err := db.Col("users").InsertOne(context.Background(), user)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	token, _ := auth.Generate(user.ID)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var c creds
	_ = json.NewDecoder(r.Body).Decode(&c)
	var user models.User
	err := db.Col("users").FindOne(context.Background(), map[string]string{"email": c.Email}).Decode(&user)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(c.Password)) != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token, _ := auth.Generate(user.ID)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
