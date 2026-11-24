package main

import "net/http"

func (cfg *apiConfig) handlerValidate(w http.ResponseWriter, r *http.Request) {
	if len(r.) > 140 {
		respondWithError(w, r.Response.StatusCode)
	}
}

func respondWithError(w http.ResponseWriter, code int, msg string) {

}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {

}
