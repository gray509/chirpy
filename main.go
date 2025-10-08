package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/gray509/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQ            *database.Queries
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)

	apicfg := &apiConfig{dbQ: dbQueries}
	serMux := http.NewServeMux()

	apphandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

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
