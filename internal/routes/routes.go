package routes

import (
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/middleware"
)

func Setup(authHandler *auth.AuthHandler, authMiddleware *middleware.AuthMiddleware) *http.ServeMux {
	mux := http.NewServeMux()

	RegisterAuthRoutes(mux, authHandler, authMiddleware)

	return mux
}
