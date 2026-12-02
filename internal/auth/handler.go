package auth

import (
	"net/http"

	"github.com/markbates/goth/gothic"
)

func GoogleLogin(w http.ResponseWriter, r *http.Request) {
	r = gothic.GetContextWithProvider(r, "google")

	gothic.BeginAuthHandler(w, r)
}
