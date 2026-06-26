package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"ticket-system/internal/handlers"
	"ticket-system/internal/middleware"
	"ticket-system/internal/store"
	"ticket-system/internal/utils"
)

func main() {
	// ── Configuration ────────────────────────────────────────────────────────
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "change-me-in-production-secret-key"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ── Dependency wiring ────────────────────────────────────────────────────
	s := store.New()
	authH := handlers.NewAuthHandler(s, jwtSecret)
	ticketH := handlers.NewTicketHandler(s)

	authMiddleware := middleware.Authenticate(jwtSecret)

	// ── Router ───────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	// Health check (public)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Auth routes (public)
	mux.HandleFunc("POST /auth/register", authH.Register)
	mux.HandleFunc("POST /auth/login", authH.Login)

	// Ticket routes (protected — wrap each handler individually)
	mux.Handle("POST /tickets", authMiddleware(http.HandlerFunc(ticketH.Create)))
	mux.Handle("GET /tickets", authMiddleware(http.HandlerFunc(ticketH.List)))
	mux.Handle("GET /tickets/{id}", authMiddleware(http.HandlerFunc(ticketH.GetByID)))
	mux.Handle("PATCH /tickets/{id}/status", authMiddleware(http.HandlerFunc(ticketH.UpdateStatus)))

	// ── Server ───────────────────────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", port)
	log.Printf("ticket-system listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
