package main

import (
	"log"
	"net/http"
	"os"

	"knowxtra-backend/db"
	"knowxtra-backend/gcs"
	"knowxtra-backend/handlers"
	"knowxtra-backend/middleware"
)

func main() {
	// Initialize MongoDB
	db.ConnectDB()

	// Initialize GCS
	if err := gcs.InitGCS(); err != nil {
		log.Printf("GCS initialization warning: %v. Uploads will fail until configured.", err)
	}

	// Setup Mux with Go 1.22+ routing features
	mux := http.NewServeMux()

	// --- Public API Routes ---
	mux.HandleFunc("GET /api/quotes", handlers.GetQuotes)
	mux.HandleFunc("GET /api/articles", handlers.GetArticles)
	mux.HandleFunc("GET /api/articles/{id}", handlers.GetArticleByID)
	mux.HandleFunc("GET /api/events", handlers.GetEvents)
	mux.HandleFunc("GET /api/events/{id}", handlers.GetEventByID)
	mux.HandleFunc("GET /api/products", handlers.GetProducts)
	mux.HandleFunc("GET /api/products/{id}", handlers.GetProductByID)

	// --- Auth & Admin Login Route ---
	mux.HandleFunc("POST /api/admin/login", handlers.LoginAdmin)
	mux.HandleFunc("POST /api/admin/change-password", middleware.RequireAdmin(handlers.ChangeAdminPassword))

	// --- Admin CRUD Routes (JWT Guard Protected) ---
	// Quotes CRUD
	mux.HandleFunc("POST /api/quotes", middleware.RequireAdmin(handlers.CreateQuote))
	mux.HandleFunc("PUT /api/quotes/{id}", middleware.RequireAdmin(handlers.UpdateQuote))
	mux.HandleFunc("DELETE /api/quotes/{id}", middleware.RequireAdmin(handlers.DeleteQuote))

	// Articles CRUD
	mux.HandleFunc("POST /api/articles", middleware.RequireAdmin(handlers.CreateArticle))
	mux.HandleFunc("PUT /api/articles/{id}", middleware.RequireAdmin(handlers.UpdateArticle))
	mux.HandleFunc("DELETE /api/articles/{id}", middleware.RequireAdmin(handlers.DeleteArticle))

	// Events CRUD
	mux.HandleFunc("POST /api/events", middleware.RequireAdmin(handlers.CreateEvent))
	mux.HandleFunc("PUT /api/events/{id}", middleware.RequireAdmin(handlers.UpdateEvent))
	mux.HandleFunc("DELETE /api/events/{id}", middleware.RequireAdmin(handlers.DeleteEvent))

	// Products CRUD
	mux.HandleFunc("POST /api/products", middleware.RequireAdmin(handlers.CreateProduct))
	mux.HandleFunc("PUT /api/products/{id}", middleware.RequireAdmin(handlers.UpdateProduct))
	mux.HandleFunc("DELETE /api/products/{id}", middleware.RequireAdmin(handlers.DeleteProduct))

	// Upload API
	mux.HandleFunc("POST /api/upload", middleware.RequireAdmin(handlers.UploadImageHandler))

	// Orders Admin Endpoints
	mux.HandleFunc("GET /api/admin/orders", middleware.RequireAdmin(handlers.GetOrders))
	mux.HandleFunc("PUT /api/admin/orders/{id}/shipping-status", middleware.RequireAdmin(handlers.UpdateOrderShippingStatus))
	mux.HandleFunc("PUT /api/admin/orders/{id}/payment-status", middleware.RequireAdmin(handlers.UpdateOrderPaymentStatus))

	// Payment Integration Routes
	mux.HandleFunc("POST /api/payments/initialize", handlers.InitializePayment)
	mux.HandleFunc("POST /api/payments/verify", handlers.VerifyPayment)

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
