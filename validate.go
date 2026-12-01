package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func handlerValidate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	type returnVals struct {
		Clean_Body string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	const maxChirpLength = 140
	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	cleanStr := filterProfanity(params.Body, badWords)

	respondWithJSON(w, http.StatusOK, returnVals{
		Clean_Body: cleanStr,
	})
}

func filterProfanity(body string, badWords map[string]struct{}) string {
	stringList := strings.Split(body, " ")

	for i, word := range stringList {
		tmp := strings.ToLower(word)
		if _, ok := badWords[tmp]; ok {
			stringList[i] = "****"
		}
	}
	return strings.Join(stringList, " ")
}
