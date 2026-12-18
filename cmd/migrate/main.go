package main

import (
	"log"

	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/felipedestro/todolist/api/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Conexão com o banco de dados estabelecida. Aplicando migrations...")

	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("erro ao fechar a conexão com o banco: %v", err)
		}
	}()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Migrations aplicadas com sucesso!")
}
