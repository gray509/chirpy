package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/chirpy/internal/auth"
)

type r_email_pass_time struct {
	Email              string `json:"email"`
	Password           string `json:"password"`
	Expires_in_seconds int
}

type User_Token struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
}

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	rBody := r_email_pass_time{}
	if err := decoder.Decode(&rBody); err != nil {
		resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
		return
	}
	// checking the expiration time
	if rBody.Expires_in_seconds == 0 {
		rBody.Expires_in_seconds = 3600
	} else if rBody.Expires_in_seconds > 3600 {
		rBody.Expires_in_seconds = 3600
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
	expireString := strconv.Itoa(rBody.Expires_in_seconds) + "s"
	log.Println(expireString)
	expireTime, err := time.ParseDuration(expireString)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error converting expiration time to time.Duration", err)
		return
	}
	// making JWT
	token, err := auth.MakeJWT(user.ID, cfg.secret, expireTime)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error making JWT", err)
		return
	}

	respondWithJSON(w, http.StatusOK, User_Token{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     token,
	})

}
