package routes

import (
	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/middleware"
	"github.com/felipedestro/todolist/api/internal/router"
)

func RegisterAuthRoutes(r *router.Router, handler *auth.AuthHandler, middleware *middleware.AuthMiddleware) {
	auth := r.Group("/auth")

	auth.Get("/google", handler.GoogleLogin)
	auth.Get("/google/callback", handler.GoogleCallback)

	auth.Post("/register", handler.Register)
	auth.Post("/login", handler.Login)
	auth.Post("/logout", handler.Logout)

	auth.Get("/me", handler.Me, middleware.RequireAuth)
}
