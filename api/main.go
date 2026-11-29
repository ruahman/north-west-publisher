package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// listenAddr returns the address to listen on, taken from PORT (default 8080).
func listenAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

// newMux builds the API's request router.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World! air")
	})
	return mux
}

func main() {
	addr := listenAddr()
	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, newMux()))
}
