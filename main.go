package main

import (
	"log"

	"github.com/felipedestro/todolist/api/internal/app"
)

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := application.Close(); err != nil {
			log.Printf("erro ao fechar o banco: %v", err)
		}
	}()

	log.Println("Banco de dados conectado com sucesso!")
}
