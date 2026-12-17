package main

import (
	"net/http"

	"github.com/HanzJimmer/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "no valid token", err)
		return
	}
	err = cfg.db.RevokeToken(r.Context(), refToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error revoking token", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
