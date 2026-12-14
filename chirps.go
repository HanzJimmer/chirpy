package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/HanzJimmer/chirpy/internal/auth"
	"github.com/HanzJimmer/chirpy/internal/database"
	"github.com/google/uuid"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerChirpsCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "401 Unauthorized - no header set", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't validate JWT", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	chirp := parameters{}
	err = decoder.Decode(&chirp)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error retrieving chirp", err)
		return
	}

	validatedChirp, err := validate_chirp(chirp.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "error validating chirp", err)
		return
	}

	chirpParam := database.CreateChirpParams{
		Body:   validatedChirp,
		UserID: userID,
	}

	data, err := cfg.db.CreateChirp(r.Context(), chirpParam)
	if err != nil {
		log.Printf("error creating chirp: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	fullChirp := Chirp{
		ID:        data.ID,
		CreatedAt: data.CreatedAt.Time,
		UpdatedAt: data.UpdatedAt.Time,
		Body:      data.Body,
		UserID:    data.UserID,
	}

	respondWithJSON(w, http.StatusCreated, fullChirp)
}
