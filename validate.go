package main

import (
	"fmt"
	"strings"
)

func validate_chirp(body string) (string, error) {
	// type parameters struct {
	// 	Body string `json:"body"`
	// }
	// type returnVals struct {
	// 	Clean_Body string `json:"cleaned_body"`
	//}

	const maxChirpLength = 140
	if len(body) > maxChirpLength {
		return "", fmt.Errorf("chirp too long")
	}

	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	cleanStr := filterProfanity(body, badWords)

	return cleanStr, nil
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
