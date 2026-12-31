package routes

import (
	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/middleware"
	"github.com/felipedestro/todolist/api/internal/router"
)

type AuthRoutes struct {
	handler    *auth.AuthHandler
	middleware *middleware.AuthMiddleware
	limiter    *middleware.RateLimiter
}

func NewAuthRoutes(
	handler *auth.AuthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimiter *middleware.RateLimiter,
) *AuthRoutes {
	return &AuthRoutes{
		handler:    handler,
		middleware: authMiddleware,
		limiter:    rateLimiter,
	}
}

func (a *AuthRoutes) Register(r *router.Router) {
	auth := r.Group("/auth")

	auth.Get("/google", a.handler.GoogleLogin, a.limiter.Limit)
	auth.Get("/google/callback", a.handler.GoogleCallback)

	auth.Post("/register", a.handler.Register, a.limiter.Limit)
	auth.Post("/login", a.handler.Login, a.limiter.Limit)
	auth.Post("/logout", a.handler.Logout)

	auth.Get("/me", a.handler.Me, a.middleware.RequireAuth)
}
