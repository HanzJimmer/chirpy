package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/HanzJimmer/chirpy/internal/auth"
	"github.com/HanzJimmer/chirpy/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	userData := parameters{}
	err := decoder.Decode(&userData)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error retrieving user data", err)
		return
	}
	if userData.Password == "" {
		respondWithError(w, http.StatusBadRequest, "password required", err)
		return
	}

	hashPass, err := auth.HashPassword(userData.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error hashing password", err)
		return
	}

	userParams := database.CreateUserParams{Email: userData.Email, HashedPassword: hashPass}

	dbUser, err := cfg.db.CreateUser(r.Context(), userParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating user", err)
		return
	}

	user := User{ID: dbUser.ID, CreatedAt: dbUser.CreatedAt, UpdatedAt: dbUser.UpdatedAt, Email: dbUser.Email}

	respondWithJSON(w, http.StatusCreated, user)
}
