package auth

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/markbates/goth/gothic"
)

func GoogleLogin(w http.ResponseWriter, r *http.Request) {
	r = gothic.GetContextWithProvider(r, "google")

	gothic.BeginAuthHandler(w, r)
}

func GoogleCallback(w http.ResponseWriter, r *http.Request) {
	r = gothic.GetContextWithProvider(r, "google")

	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		log.Printf("erro na autenticação: %v", err)
		http.Error(w, "Falha na autenticação", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(map[string]string{
		"name":  user.Name,
		"email": user.Email,
	})
	if err != nil {
		log.Printf("erro ao escrever JSON: %v", err)
	}
}
