package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/HanzJimmer/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type response struct {
		NewToken string `json:"token"`
	}
	refToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "no valid token", errors.New(""))
		return
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), refToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "error retrieving user", err)
		return
	}

	newToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)

	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't validate token", err)
		return
	}
	respondWithJSON(w, http.StatusOK, response{NewToken: newToken})
}
