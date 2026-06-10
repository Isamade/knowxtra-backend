package main

import (
	"log"
	"net/http"
	"os"

	"knowxtra-backend/handlers"
)

func main() {
	// Setup Mux with Go 1.22+ routing features
	mux := http.NewServeMux()

	// Register Routes
	mux.HandleFunc("GET /api/quotes", handlers.GetQuotes)
	mux.HandleFunc("GET /api/articles", handlers.GetArticles)
	mux.HandleFunc("GET /api/articles/{id}", handlers.GetArticleByID)
	mux.HandleFunc("GET /api/events", handlers.GetEvents)
	mux.HandleFunc("GET /api/events/{id}", handlers.GetEventByID)

	// Apply Middlewares
	handler := loggingMiddleware(corsMiddleware(mux))

	// Get Port from environment, default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting KnowXtra Go Backend on port %s...", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// corsMiddleware sets up CORS headers and handles preflight OPTIONS requests
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs incoming HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
