package auth

import (
	"fmt"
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

	fmt.Fprintln(w, "Cookie criado")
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

	fmt.Fprintln(w, parts[0])
}
