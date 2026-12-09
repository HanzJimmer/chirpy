package main

import (
	"encoding/json"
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
		respondWithError(w, http.StatusInternalServerError, "Error retrieving email", err)
		return
	}

	data, err := cfg.db.CreateUser(r.Context(), userEmail.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating user", err)
		return
	}

	user := User{ID: data.ID.UUID, CreatedAt: data.CreatedAt, UpdatedAt: data.UpdatedAt, Email: data.Email}

	respondWithJSON(w, http.StatusCreated, user)
}
