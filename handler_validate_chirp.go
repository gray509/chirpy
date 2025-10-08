package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type reqBody struct {
	Body string `json:"body"`
}
type Clean struct {
	Cleaned_body string `json:"cleaned_body"`
}

func validateChirpHandler(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	rBody := reqBody{}
	err := decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}

	if len(rBody.Body) > 140 {
		resWithErr(w, http.StatusBadRequest, "Exceeded character limit", err)
		return
	}

	respondWithJSON(w, http.StatusOK, cleanBody(rBody.Body))

}

func cleanBody(body string) Clean {
	clean := make([]string, 0)
	words := strings.Split(body, " ")
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		if lowerWord == "kerfuffle" || lowerWord == "sharbert" || lowerWord == "fornax" {
			word = "****"
		}
		clean = append(clean, word)
	}
	return Clean{
		Cleaned_body: strings.Join(clean, " "),
	}
}
