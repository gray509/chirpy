package main

import "net/http"

func handler(res http.ResponseWriter, req *http.Request) {
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(http.StatusText(http.StatusOK)))
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
}
