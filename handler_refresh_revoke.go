package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gray509/chirpy/internal/auth"
)

type JWTtoken struct {
	Token string `json:"token"`
}

func (cfg *apiConfig) refreshHandler(w http.ResponseWriter, r *http.Request) {
	headerRefreshToken, err := auth.GetBearerToken(r.Header)
	log.Printf("refresh: %s", headerRefreshToken)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error getting header refresh token", err)
		return
	}
	refresh_token, err := cfg.dbQ.GetUserFromRefreshToken(r.Context(), headerRefreshToken)
	if err == sql.ErrNoRows || refresh_token.ExpiresAt.Before(time.Now()) || refresh_token.RevokedAt.Valid {
		resWithErr(w, http.StatusUnauthorized, "refresh token issue", err)
		return
	}
	log.Print("fffbbbbbbbbbbbbbbbbbbbfff")
	// converting expiration time to time.Duration
	jwtExpireTime, err := time.ParseDuration("3600s")
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error converting expiration time to time.Duration", err)
		return
	}
	// making JWT
	token, err := auth.MakeJWT(refresh_token.UserID, cfg.secret, jwtExpireTime)
	if err != nil {
		resWithErr(w, http.StatusUnauthorized, "Error making JWT", err)
		return
	}
	respondWithJSON(w, http.StatusOK, JWTtoken{
		Token: token,
	})
}

func (cfg *apiConfig) revokeHandler(w http.ResponseWriter, r *http.Request) {
	headerRefreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		resWithErr(w, http.StatusInternalServerError, "Error getting header refresh token", err)
		return
	}

	err = cfg.dbQ.RevokeToken(r.Context(), headerRefreshToken)
	if err == sql.ErrNoRows {
		resWithErr(w, http.StatusUnauthorized, "refresh token issue", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
