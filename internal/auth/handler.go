package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/felipedestro/todolist/api/internal/repository"
	"github.com/felipedestro/todolist/api/internal/services"
	"github.com/markbates/goth/gothic"
)

type AuthHandler struct {
	authService    *services.AuthService
	sessionManager *scs.SessionManager
}

func NewAuthHandler(authService *services.AuthService, sessionManager *scs.SessionManager) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		sessionManager: sessionManager,
	}
}

func (s *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	r = gothic.GetContextWithProvider(r, "google")

	gothic.BeginAuthHandler(w, r)
}

func (s *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	r = gothic.GetContextWithProvider(r, "google")

	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		log.Printf("erro na autenticação: %v", err)
		http.Error(w, "Falha na autenticação", http.StatusInternalServerError)
		return
	}

	authenticatedUser, err := s.authService.LoginWithGoogle(user)
	if err != nil {
		if errors.Is(err, services.ErrAccountLinkRequired) {
			http.Error(w, "Vinculação de conta necessária", http.StatusConflict)
			return
		}

		log.Printf("erro ao autenticar usuário: %v", err)
		http.Error(w, "Falha na autenticação", http.StatusInternalServerError)
		return
	}

	if err := s.sessionManager.RenewToken(r.Context()); err != nil {
		log.Printf("erro ao iniciar sessão: %v", err)
		http.Error(w, "Falha ao iniciar sessão", http.StatusInternalServerError)
		return
	}

	s.sessionManager.Put(r.Context(), "user_id", authenticatedUser.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(map[string]any{
		"id":    authenticatedUser.ID,
		"name":  authenticatedUser.Name,
		"email": authenticatedUser.Email,
	})
	if err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}

func (s *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sessionManager.Get(r.Context(), "user_id").(uint)

	if !ok || userID == 0 {
		http.Error(w, "Usuário não autenticado", http.StatusUnauthorized)
		return
	}

	user, err := s.authService.GetAuthenticatedUser(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			http.Error(w, "usuário não existe", http.StatusUnauthorized)
			return
		}

		log.Printf("erro ao localizar usuário: %v", err)
		http.Error(w, "Falha ao recuperar usuário", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(map[string]any{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
	if err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}
