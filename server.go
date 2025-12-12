package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

var isHealthy int32 = 1 // 1: Healthy, 0: Unhealthy

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/boom", boomHandler)
	mux.HandleFunc("/slow", slowHandler) // 5초 걸리는 느린 요청

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// 1. 서버를 고루틴으로 실행 (비동기)
	go func() {
		log.Println("Starting server on port 8080...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 2. 종료 시그널 대기 (SIGINT, SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // 시그널이 올 때까지 블로킹
	log.Println("Shutting down server...")

	// 3. Graceful Shutdown (최대 10초 대기)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /")
	fmt.Fprint(w, "Hello SRE")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if atomic.LoadInt32(&isHealthy) == 1 {
		// log.Println("GET /health - OK") // Liveness Probe 로그가 너무 많아서 주석 처리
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
	atomic.StoreInt32(&isHealthy, 0)
	fmt.Fprint(w, "BOOM! Server is now unhealthy.")
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /slow - Start sleeping (5s)...")
	time.Sleep(5 * time.Second)
	log.Println("GET /slow - Wake up!")
	fmt.Fprint(w, "Sorry for waiting!")
}
