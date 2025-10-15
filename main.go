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
	platform       string
	secret         string
	apiKey         string
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)

	apicfg := &apiConfig{dbQ: dbQueries, platform: os.Getenv("PLATFORM"), secret: os.Getenv("SECRET"), apiKey: os.Getenv("POLKA_KEY")}
	serMux := http.NewServeMux()

	apphandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	//endpoints
	serMux.Handle("/app/", apicfg.middlewareMetricsInc(apphandler))
	serMux.HandleFunc("POST /admin/reset", apicfg.resetHandler)
	serMux.HandleFunc("POST /api/users", apicfg.addUsersHandler)
	serMux.HandleFunc("POST /api/chirps", apicfg.addChirpsHandler)
	serMux.HandleFunc("POST /api/login", apicfg.loginHandler)
	serMux.HandleFunc("POST /api/refresh", apicfg.refreshHandler)
	serMux.HandleFunc("POST /api/revoke", apicfg.revokeHandler)
	serMux.HandleFunc("POST /api/polka/webhooks", apicfg.webhooksHandler)

	serMux.HandleFunc("GET /admin/metrics", apicfg.metricsHandler)
	serMux.HandleFunc("GET /api/healthz", handler)
	serMux.HandleFunc("GET /api/chirps", apicfg.getChirpsHandler)

	serMux.HandleFunc("PUT /api/users", apicfg.updateUsersHandler)

	serMux.HandleFunc("DELETE /api/chirps/{chirpID}", apicfg.deleteChirpsHandler)

	server := &http.Server{
		Handler: serMux,
		Addr:    ":8080",
	}

	log.Fatal(server.ListenAndServe())

}
