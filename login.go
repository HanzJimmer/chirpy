package main

import (
	"encoding/json"
	"net/http"

	"github.com/HanzJimmer/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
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

	user := User{ID: dbUser.ID, CreatedAt: dbUser.CreatedAt, UpdatedAt: dbUser.UpdatedAt, Email: dbUser.Email}

	respondWithJSON(w, http.StatusOK, user)
}
