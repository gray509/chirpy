package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/chirpy/internal/auth"
	"github.com/gray509/chirpy/internal/database"
)

type r_userId_body struct {
	Body    string    `json:"body"`
	User_id uuid.UUID `json:"user_id"`
}
type Chirps struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	User_id   uuid.UUID `json:"user_id"`
}

const MAX_CHAR = 140

func (cfg *apiConfig) addChirpsHandler(w http.ResponseWriter, r *http.Request) {
	// getting token for authorization
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error getting header jwt token", err)
		return
	}
	log.Printf("Access: %s", token)
	// validating token
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error validating token", err)
		return
	}

	// decoding Json
	decoder := json.NewDecoder(r.Body)
	rBody := r_userId_body{}
	err = decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}
	// checking character limit
	if len(rBody.Body) > MAX_CHAR {
		resWithErr(w, http.StatusBadRequest, "Exceeded character limit", err)
		return
	}
	body := cleanBody(rBody.Body)

	// creating chirp db
	chirp, err := cfg.dbQ.CreateChirp(r.Context(), database.CreateChirpParams{Body: body, UserID: userId})
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Database issue", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, Chirps{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		User_id:   chirp.UserID,
	})
}

func cleanBody(body string) string {
	clean := make([]string, 0)
	words := strings.Split(body, " ")
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		if lowerWord == "kerfuffle" || lowerWord == "sharbert" || lowerWord == "fornax" {
			word = "****"
		}
		clean = append(clean, word)
	}
	return strings.Join(clean, " ")
}

func (cfg *apiConfig) getAllChirpsHandler(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.dbQ.GetAllChirps(r.Context())
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Database issue", err)
		return
	}
	jsonChirps := make([]Chirps, 0)
	for _, chirp := range chirps {
		jsonChirps = append(jsonChirps, Chirps{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			User_id:   chirp.UserID,
		})
	}
	respondWithJSON(w, http.StatusOK, jsonChirps)
}

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {
	chirpIDS := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDS)
	if err != nil {
		resWithErr(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	chirp, err := cfg.dbQ.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		resWithErr(w, http.StatusNotFound, "Couldn't get chirp", err)
		return
	}
	respondWithJSON(w, http.StatusOK, Chirps{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		User_id:   chirp.UserID,
	})

}
