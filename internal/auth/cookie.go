// Package auth gerencia a autenticação da aplicação
package auth

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func (h *CookieHandler) SetCookie(w http.ResponseWriter, r *http.Request) {
	value := "hellp_fe"
	signature := Sign(value, h.secret)

	http.SetCookie(w, &http.Cookie{
		Name:     "todolist_test",
		Value:    value + "." + signature,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})

	if _, err := fmt.Fprintln(w, "Cookie criado"); err != nil {
		log.Printf("erro ao escrever resposta HTTP: %v", err)
	}
}

func (h *CookieHandler) GetCookie(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("todolist_test")
	if err != nil {
		http.Error(w, "Cookie não encontrado", http.StatusUnauthorized)
		return
	}

	parts := strings.SplitN(cookie.Value, ".", 2)

	if len(parts) != 2 {
		http.Error(w, "Cookie inválido", http.StatusUnauthorized)
		return
	}

	if !Verify(parts[0], parts[1], h.secret) {
		http.Error(w, "Assinatura inválida", http.StatusUnauthorized)
		return
	}

	if _, err := fmt.Fprintln(w, parts[0]); err != nil {
		log.Printf("erro ao escrever resposta HTTP: %v", err)
	}
}
