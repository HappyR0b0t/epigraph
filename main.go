package main

import (
	"bibliomancy/client"
	"bibliomancy/handler"
	"bibliomancy/service"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// 1. Init Client
	cli := client.NewClient()

	// 2. Init Service
	svc := service.NewQuoteService(cli)

	// 3. Init Handler
	h := handler.NewHandler(svc)

	// 4. Router
	mux := http.NewServeMux()
	mux.HandleFunc("GET /quote", h.HandleQuote)

	// 5. Server
	port := ":8080"
	server := &http.Server{
		Addr:         port,
		Handler:      enableCors(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Printf("Bibliomancy service starting on port %s...\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func enableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
