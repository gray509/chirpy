package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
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
func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {
	author_id := r.URL.Query().Get("author_id")
	sort := r.URL.Query().Get("sort")
	if author_id == "" {
		cfg.getAllChirpsHandler(w, r, sort)
		return
	}
	cfg.getChirpsByIDHandler(w, r, author_id, sort)
}

func (cfg *apiConfig) getAllChirpsHandler(w http.ResponseWriter, r *http.Request, sort string) {
	chirps, err := cfg.dbQ.GetAllChirps(r.Context())
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Database issue", err)
		return
	}
	respondWithChirps(w, chirps, sort)
}

func (cfg *apiConfig) getChirpsByIDHandler(w http.ResponseWriter, r *http.Request, userIDstring, sort string) {
	userID, err := uuid.Parse(userIDstring)
	if err != nil {
		resWithErr(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	chirps, err := cfg.dbQ.GetChirpByUserID(r.Context(), userID)
	if err != nil {
		resWithErr(w, http.StatusNotFound, "Couldn't get chirp", err)
		return
	}
	respondWithChirps(w, chirps, sort)
}

func (cfg *apiConfig) deleteChirpsHandler(w http.ResponseWriter, r *http.Request) {
	// getting token for authorization
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error getting header jwt token", err)
		return
	}
	// validating token
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error validating token", err)
		return
	}
	chirpIDS := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDS)
	if err != nil {
		resWithErr(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	chirp, err := cfg.dbQ.GetChirpByID(r.Context(), chirpID)
	if chirp.UserID != userId {
		resWithErr(w, http.StatusForbidden, "user not allowed deletion of this chirp", err)
		return
	}
	_, err = cfg.dbQ.DeleteChirp(r.Context(), database.DeleteChirpParams{ID: chirpID, UserID: userId})
	if err != nil {
		resWithErr(w, http.StatusNotFound, "chirps not found", err)
		return
	}
	respondWithJSON(w, http.StatusNoContent, nil)
}

func respondWithChirps(w http.ResponseWriter, chirps []database.Chirp, sortingOrder string) {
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
	if sortingOrder == "desc" {
		sort.Slice(jsonChirps, func(i, j int) bool { return jsonChirps[i].CreatedAt.After(jsonChirps[j].CreatedAt) })
	}
	respondWithJSON(w, http.StatusOK, jsonChirps)
}
