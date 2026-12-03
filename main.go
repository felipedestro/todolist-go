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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/auth/google", auth.GoogleLogin)
	mux.HandleFunc("GET /api/auth/google/callback", auth.GoogleCallback)

	port := ":8080"

	fmt.Println("Servidor iniciando na porta", port)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal(err)
	}
}
