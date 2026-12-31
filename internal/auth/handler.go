package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/felipedestro/todolist/api/internal/dto"
	"github.com/felipedestro/todolist/api/internal/middleware"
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

	response := dto.NewUserResponse(authenticatedUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}

func (s *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetAuthenticatedUser(r.Context())

	if !ok {
		http.Error(w, "Usuário não autenticado", http.StatusUnauthorized)
		return
	}

	response := dto.NewUserResponse(user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}

func (s *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := s.sessionManager.Destroy(r.Context()); err != nil {
		log.Printf("erro ao fazer logout: %v", err)
		http.Error(w, "erro ao fazer logout", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	request := dto.RegisterRequest{}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	user, err := s.authService.Register(request)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			http.Error(w, "e-mail já cadastrado", http.StatusConflict)
			return
		}

		if errors.Is(err, services.ErrValidation) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Error(w, "erro interno", http.StatusInternalServerError)
		log.Printf("erro ao cadastrar usuário: %v", err)
		return
	}

	if err := s.sessionManager.RenewToken(r.Context()); err != nil {
		http.Error(w, "erro ao criar sessão", http.StatusInternalServerError)
		log.Printf("erro ao criar sessão: %v", err)
		return
	}

	s.sessionManager.Put(r.Context(), "user_id", user.ID)

	response := dto.NewUserResponse(user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}

func (s *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	request := dto.LoginRequest{}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	user, err := s.authService.Login(request)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if errors.Is(err, services.ErrValidation) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Error(w, "erro ao fazer login", http.StatusInternalServerError)
		log.Printf("erro ao fazer login: %v", err)
		return
	}

	if err := s.sessionManager.RenewToken(r.Context()); err != nil {
		http.Error(w, "erro ao criar sessão", http.StatusInternalServerError)
		log.Printf("erro ao criar sessão: %v", err)
		return
	}

	s.sessionManager.Put(r.Context(), "user_id", user.ID)

	response := dto.NewUserResponse(user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}
