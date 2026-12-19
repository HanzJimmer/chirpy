package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/HanzJimmer/chirpy/internal/auth"
	"github.com/HanzJimmer/chirpy/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	type response struct {
		User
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

	tokenString, err := auth.MakeJWT(dbUser.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating token", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()

	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		UserID:    dbUser.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24 * 60),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't save refresh token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:          dbUser.ID,
			CreatedAt:   dbUser.CreatedAt,
			UpdatedAt:   dbUser.UpdatedAt,
			Email:       dbUser.Email,
			IsChirpyRed: dbUser.IsChirpyRed,
		},
		Token:        tokenString,
		RefreshToken: refreshToken,
	})
}
