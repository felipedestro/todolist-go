package dto

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/felipedestro/todolist/api/internal/model"
)

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type RegisterRequest struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewUserResponse(user *model.User) UserResponse {
	return UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
}

func (r RegisterRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("nome obrigatório")
	}

	if strings.TrimSpace(r.Email) == "" {
		return errors.New("email obrigatório")
	}

	address, err := mail.ParseAddress(r.Email)
	if err != nil || address.Address != r.Email {
		return errors.New("insira um e-mail válido")
	}

	if utf8.RuneCountInString(r.Password) < 8 {
		return errors.New("a senha deve ter no mínimo 8 caracteres")
	}

	if len(r.Password) > 72 {
		return errors.New("a senha não deve exceder 72 bytes")
	}

	if r.Password != r.PasswordConfirmation {
		return errors.New("As senhas devem ser iguais")
	}

	return nil
}

func (r LoginRequest) Validate() error {
	if strings.TrimSpace(r.Email) == "" {
		return errors.New("email obrigatório")
	}

	address, err := mail.ParseAddress(r.Email)
	if err != nil || address.Address != r.Email {
		return errors.New("insira um e-mail válido")
	}

	if r.Password == "" {
		return errors.New("senha obrigatória")
	}

	return nil
}
