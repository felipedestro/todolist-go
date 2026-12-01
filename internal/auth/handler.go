package auth

import (
	"fmt"
	"net/http"
)

func GoogleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{ iniciando login com google }`)
}
