package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/chirpy/internal/auth"
	"github.com/gray509/chirpy/internal/database"
)

type r_email_pass struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type User struct {
	ID            uuid.UUID `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Email         string    `json:"email"`
	Is_chirpy_red bool      `json:"is_chirpy_red"`
}

func (cfg *apiConfig) addUsersHandler(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	rBody := r_email_pass{}
	err := decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}
	hashedPass, err := auth.HashPassword(rBody.Password)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't hash password", err)
		return
	}

	user, err := cfg.dbQ.CreateUser(r.Context(), database.CreateUserParams{
		Email:          rBody.Email,
		HashedPassword: hashedPass,
	})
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

func (cfg *apiConfig) updateUsersHandler(w http.ResponseWriter, r *http.Request) {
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

	decoder := json.NewDecoder(r.Body)
	rBody := r_email_pass{}
	err = decoder.Decode(&rBody)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}
	hashedPass, err := auth.HashPassword(rBody.Password)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't hash password", err)
		return
	}
	user, err := cfg.dbQ.UpdateEmailPass(r.Context(), database.UpdateEmailPassParams{
		Email:          rBody.Email,
		HashedPassword: hashedPass,
		ID:             userId,
	})

	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error with database", err)
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		ID:            user.ID,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
		Email:         user.Email,
		Is_chirpy_red: user.IsChirpyRed,
	})

}
