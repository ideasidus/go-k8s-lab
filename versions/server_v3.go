package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

var isHealthy int32 = 1 // 1: Healthy, 0: Unhealthy

func main() {
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/boom", boomHandler) // 서버를 고장내는 버튼
	log.Println("Server is running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /")
	fmt.Fprint(w, "Hello SRE")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if atomic.LoadInt32(&isHealthy) == 1 {
		log.Println("GET /health - OK")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	} else {
		log.Println("GET /health - 500 Internal Server Error (Unhealthy)")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Unhealthy")
	}
}

func boomHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /boom - Server is going down!")
	atomic.StoreInt32(&isHealthy, 0) // 상태를 비정상으로 변경
	fmt.Fprint(w, "BOOM! Server is now unhealthy.")
}
