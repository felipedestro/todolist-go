package routes

import (
	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/middleware"
	"github.com/felipedestro/todolist/api/internal/router"
)

func Setup(authHandler *auth.AuthHandler, authMiddleware *middleware.AuthMiddleware) *router.Router {
	r := router.New()

	api := r.Group("/api")

	RegisterAuthRoutes(api, authHandler, authMiddleware)

	return r
}
