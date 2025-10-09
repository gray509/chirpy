package main

import (
	"log"
	"net/http"
)

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(http.StatusText((http.StatusForbidden))))
		return
	}
	// reset server hits to 0
	cfg.fileserverHits.Store(0)
	s := "Hits: 0"
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(s))

	//delete all users records
	err := cfg.dbQ.ResetUsersTable(r.Context())
	if err != nil {
		log.Fatal(err)
	}
}
