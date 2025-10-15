package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gray509/chirpy/internal/auth"
	"github.com/gray509/chirpy/internal/database"
)

type r_polka struct {
	Event string `json:"event"`
	Data  struct {
		UserID string `json:"user_id"`
	} `json:"data"`
}

func (cfg *apiConfig) webhooksHandler(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error getting header api key", err)
		return
	}
	if apiKey != cfg.apiKey {
		resWithErr(w, http.StatusUnauthorized, "invalid api key", err)
		return
	}
	decoder := json.NewDecoder(r.Body)
	rBody := r_polka{}
	err = decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}

	if rBody.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}
	userID, err := uuid.Parse(rBody.Data.UserID)
	if err != nil {

	}
	err = cfg.dbQ.UpadateRedStatus(r.Context(), database.UpadateRedStatusParams{
		ID:          userID,
		IsChirpyRed: true,
	})
	if err != nil {
		resWithErr(w, http.StatusNotFound, "chirps not found", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
