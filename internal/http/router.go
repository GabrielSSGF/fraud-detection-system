package http

import (
	"net/http"

	authpkg "github.com/GabrielSSGF/fraud-detection-system/internal/auth"
	"github.com/GabrielSSGF/fraud-detection-system/internal/middleware"
	txpkg "github.com/GabrielSSGF/fraud-detection-system/internal/transactions"
)

func methodHandler(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	authHandler := authpkg.NewHandler(nil)
	transactionHandler := txpkg.NewHandler(nil)

	// Health
	mux.HandleFunc("/health", methodHandler("GET", health))

	// Auth
	mux.HandleFunc("/auth/register", methodHandler("POST", authHandler.Register))
	mux.HandleFunc("/auth/login", methodHandler("POST", authHandler.Login))
	mux.HandleFunc("/auth/refresh", methodHandler("POST", authHandler.Refresh))
	mux.HandleFunc("/auth/logout", methodHandler("POST", authHandler.Logout))
	mux.HandleFunc("/auth/me", methodHandler("GET", authHandler.Me))

	// Transactions: POST and GET list share the same path, dispatch by method
	mux.HandleFunc("/transactions", middleware.ChainFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			transactionHandler.Create(w, r)
		case "GET":
			transactionHandler.List(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}, middleware.Auth))

	// Transaction by ID: path starts with /transactions/
	mux.HandleFunc("/transactions/", middleware.ChainFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		transactionHandler.GetByID(w, r)
	}, middleware.Auth))

	return middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Logging,
		middleware.Recovery,
	)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
