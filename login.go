package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/HanzJimmer/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password         string        `json:"password"`
		Email            string        `json:"email"`
		ExpiresInSeconds time.Duration `json:"expires_in_seconds"`
	}
	type response struct {
		User         User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	emailPasswordError := "incorrect email or password"
	decoder := json.NewDecoder(r.Body)
	userData := parameters{}
	err := decoder.Decode(&userData)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, emailPasswordError, err)
		return
	}

	dbUser, err := cfg.db.GetUserByEmail(r.Context(), userData.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, emailPasswordError, err)
		return
	}

	passMatch, err := auth.CheckPasswordHash(userData.Password, dbUser.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, emailPasswordError, err)
		return
	}
	if !passMatch {
		respondWithError(w, http.StatusUnauthorized, emailPasswordError, err)
		return
	}

	expireTime := time.Hour
	if userData.ExpiresInSeconds > 0 && userData.ExpiresInSeconds < expireTime {
		expireTime = userData.ExpiresInSeconds
	}

	tokenString, err := auth.MakeJWT(dbUser.ID, cfg.secret, expireTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        dbUser.ID,
			CreatedAt: dbUser.CreatedAt,
			UpdatedAt: dbUser.UpdatedAt,
			Email:     dbUser.Email,
		},
		Token: tokenString,
	})
}
