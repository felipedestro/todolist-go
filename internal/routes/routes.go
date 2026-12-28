package routes

import (
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
)

func Setup(authHandler *auth.AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()

	RegisterAuthRoutes(mux, authHandler)

	return mux
}
