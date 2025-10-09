package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type r_email struct {
	Email string `json:"email"`
}
type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) addUsersHandler(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	rBody := r_email{}
	err := decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}
	user, err := cfg.dbQ.CreateUser(r.Context(), rBody.Email)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error with database", err)
		return
	}
	resUser := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusCreated, resUser)
}
