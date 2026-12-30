package routes

import (
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
)

func RegisterAuthRoutes(mux *http.ServeMux, handler *auth.AuthHandler) {
	mux.HandleFunc("GET /api/auth/google", handler.GoogleLogin)
	mux.HandleFunc("GET /api/auth/google/callback", handler.GoogleCallback)
	mux.HandleFunc("GET /api/auth/me", handler.Me)
}
