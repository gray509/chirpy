package main

import (
	"encoding/json"
	"net/http"

	"github.com/gray509/chirpy/internal/auth"
)

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	rBody := r_email_pass{}
	if err := decoder.Decode(&rBody); err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}

	user, err := cfg.dbQ.GetUserByEmail(r.Context(), rBody.Email)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	match, err := auth.CheckPasswordHash(rBody.Password, user.HashedPassword)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	if !match {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	respondWithJSON(w, http.StatusOK, User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})

}
