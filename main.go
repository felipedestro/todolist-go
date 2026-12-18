package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/felipedestro/todolist/api/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Iniciando banco de dados...")

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("erro ao fechar a conexão com o banco: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Database.DBTimeout)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("erro ao conectar ao banco: %v", err)
	}

	log.Println("Conexão com o banco de dados estabelecida e migrations aplicadas com sucesso.")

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
