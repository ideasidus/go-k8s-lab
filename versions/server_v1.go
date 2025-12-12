package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	log.Println("Server is running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /")
	fmt.Fprint(w, "Hello SRE")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /health")
	fmt.Fprint(w, "OK")
}
