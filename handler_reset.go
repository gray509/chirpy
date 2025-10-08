package main

import "net/http"

func (cfg *apiConfig) resetMetricsHandler(res http.ResponseWriter, req *http.Request) {
	cfg.fileserverHits.Store(0)
	s := "Hits: 0"
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Write([]byte(s))

}
