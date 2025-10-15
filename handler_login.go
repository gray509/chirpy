package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/chirpy/internal/auth"
	"github.com/gray509/chirpy/internal/database"
)

type r_email_pass_time struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User_Token struct {
	ID            uuid.UUID `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Email         string    `json:"email"`
	Token         string    `json:"token"`
	RefreshToken  string    `json:"refresh_token"`
	Is_chirpy_red bool      `json:"is_chirpy_red"`
}

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	rBody := r_email_pass_time{}
	if err := decoder.Decode(&rBody); err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}

	// getting user from databse
	user, err := cfg.dbQ.GetUserByEmail(r.Context(), rBody.Email)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	// checking password
	match, err := auth.CheckPasswordHash(rBody.Password, user.HashedPassword)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	if !match {
		resWithErr(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	// converting expiration time to time.Duration
	jwtExpireTime, err := time.ParseDuration("3600s")
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error converting expiration time to time.Duration", err)
		return
	}
	// making JWT
	token, err := auth.MakeJWT(user.ID, cfg.secret, jwtExpireTime)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error making JWT", err)
		return
	}

	// making refresh token
	refresh_token, err := auth.MakeRefreshToken()
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error making a refresh token", err)
		return
	}
	RTokenExpireTime, err := time.ParseDuration("1440h")
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error parsing 60days duration", err)
		return
	}
	err = cfg.dbQ.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refresh_token,
		ExpiresAt: time.Now().Add(RTokenExpireTime),
		UserID:    user.ID,
	})
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Database issue", err)
		return
	}
	respondWithJSON(w, http.StatusOK, User_Token{
		ID:            user.ID,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
		Email:         user.Email,
		Token:         token,
		RefreshToken:  refresh_token,
		Is_chirpy_red: user.IsChirpyRed,
	})

}
