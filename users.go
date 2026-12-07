package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	userEmail := parameters{}
	err := decoder.Decode(&userEmail)
	if err != nil {
		log.Printf("Error retrieving email: %s", err)
		w.WriteHeader(500)
		return
	}

	data, err := cfg.db.CreateUser(r.Context(), userEmail.Email)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		w.WriteHeader(500)
		return
	}

	user := User{ID: data.ID.UUID, CreatedAt: data.CreatedAt, UpdatedAt: data.UpdatedAt, Email: data.Email}

	respondWithJSON(w, http.StatusCreated, user)
}
