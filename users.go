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
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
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

	user := User{
		ID:          dbUser.ID,
		CreatedAt:   dbUser.CreatedAt,
		UpdatedAt:   dbUser.UpdatedAt,
		Email:       dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusCreated, user)
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "no valid token", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	userData := parameters{}
	err = decoder.Decode(&userData)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "invalid new email/password", err)
		return
	}

	hashPass, err := auth.HashPassword(userData.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error hashing password", err)
		return
	}

	updateParams := database.UpdateUserParams{
		Email:          userData.Email,
		HashedPassword: hashPass,
		ID:             userID,
	}

	userNew, err := cfg.db.UpdateUser(r.Context(), updateParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		ID:          userNew.ID,
		CreatedAt:   userNew.CreatedAt,
		UpdatedAt:   userNew.UpdatedAt,
		Email:       userNew.Email,
		IsChirpyRed: userNew.IsChirpyRed,
	})
}
