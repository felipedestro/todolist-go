package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/felipedestro/todolist/api/internal/model"
	"github.com/felipedestro/todolist/api/internal/repository"
	"github.com/felipedestro/todolist/api/internal/services"
)

type contextKey string

const userContextKey contextKey = "authenticated_user"

type AuthMiddleware struct {
	sessionManager *scs.SessionManager
	authService    *services.AuthService
}

func NewAuthMiddleware(sessionManager *scs.SessionManager, authServices *services.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		sessionManager: sessionManager,
		authService:    authServices,
	}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := m.sessionManager.Get(r.Context(), "user_id").(uint)

		if !ok || userID == 0 {
			http.Error(w, "Usuário não autenticado", http.StatusUnauthorized)
			return
		}

		user, err := m.authService.GetAuthenticatedUser(userID)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				http.Error(w, "usuário não existe", http.StatusUnauthorized)
				return
			}

			log.Printf("erro ao localizar usuário: %v", err)
			http.Error(w, "Falha ao recuperar usuário", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)

		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func GetAuthenticatedUser(ctx context.Context) (*model.User, bool) {
	user, ok := ctx.Value(userContextKey).(*model.User)

	return user, ok && user != nil
}
