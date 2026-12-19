package main

import (
	"encoding/json"
	"net/http"

	"github.com/HanzJimmer/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUpgradeRed(w http.ResponseWriter, r *http.Request) {
	type Data struct {
		UserID string `json:"user_id"`
	}
	type parameters struct {
		Event string `json:"event"`
		Data  Data   `json:"data"`
	}

	reqAPIStr, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid API key", err)
		return
	}
	if reqAPIStr != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "invalid API key", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	hookBody := parameters{}
	err = decoder.Decode(&hookBody)
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(hookBody.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "user not found", err)
	}
	_, err = cfg.db.UpdateToRed(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error updating user", err)
	}
	w.WriteHeader(http.StatusNoContent)
}
