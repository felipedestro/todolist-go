package routes

import (
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/middleware"
)

func RegisterAuthRoutes(
	mux *http.ServeMux,
	handler *auth.AuthHandler,
	authMiddleware *middleware.AuthMiddleware,
) {
	mux.HandleFunc("GET /api/auth/google", handler.GoogleLogin)
	mux.HandleFunc("GET /api/auth/google/callback", handler.GoogleCallback)
	mux.Handle("GET /api/auth/me", authMiddleware.RequireAuth(http.HandlerFunc(handler.Me)))
	mux.HandleFunc("POST /api/auth/logout", handler.Logout)
}
