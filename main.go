package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) metricsHandler(res http.ResponseWriter, req *http.Request) {
	s := fmt.Sprintf("<html><body><h1>Welcome, Chirpy Admin</h1><p>Chirpy has been visited %d times!</p></body</html>", cfg.fileserverHits.Load())
	res.Header().Set("Content-Type", "text/html")
	res.Write([]byte(s))

}

func (cfg *apiConfig) resetMetricsHandler(res http.ResponseWriter, req *http.Request) {
	cfg.fileserverHits.Store(0)
	s := "Hits: 0"
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Write([]byte(s))

}

func main() {
	apicfg := &apiConfig{}
	serMux := http.NewServeMux()

	// handlers
	handler := func(res http.ResponseWriter, req *http.Request) {
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(http.StatusText(http.StatusOK)))
		res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}

	apphandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	validateChirpHandler := func(w http.ResponseWriter, r *http.Request) {
		type reqBody struct {
			Body string `json:"body"`
		}
		type isValid struct {
			Valid bool `json:"valid"`
		}

		decoder := json.NewDecoder(r.Body)
		rBody := reqBody{}
		err := decoder.Decode(&rBody)
		if err != nil {
			resWithErr(w, http.StatusInternalServerError, "Couldn't decode json", err)
			return
		}

		if len(rBody.Body) > 140 {
			resWithErr(w, http.StatusBadRequest, "Exceeded character limit", err)
			return
		}
		valid := isValid{
			Valid: true,
		}
		respondWithJSON(w, http.StatusOK, valid)

	}

	//endpoints
	serMux.Handle("/app/", apicfg.middlewareMetricsInc(apphandler))
	serMux.HandleFunc("POST /admin/reset", apicfg.resetMetricsHandler)
	serMux.HandleFunc("GET /admin/metrics", apicfg.metricsHandler)
	serMux.HandleFunc("GET /api/healthz", handler)
	serMux.HandleFunc("POST /api/validate_chirp", validateChirpHandler)
	server := &http.Server{
		Handler: serMux,
		Addr:    ":8080",
	}

	log.Fatal(server.ListenAndServe())

}
