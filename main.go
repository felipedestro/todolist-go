package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	auth.SetupGoogle(cfg)

	if err := auth.SetupSession(cfg); err != nil {
		log.Fatal(err)
	}

	cookieHandler := auth.NewCookieHandler([]byte(cfg.CookieSecret))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /test/cookie/set", cookieHandler.SetCookie)
	mux.HandleFunc("GET /test/cookie/get", cookieHandler.GetCookie)

	fmt.Println("Servidor iniciando na porta 3000")

	if err := http.ListenAndServe(":3000", mux); err != nil {
		log.Fatal(err)
	}
}
