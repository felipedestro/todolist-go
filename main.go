package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/felipedestro/todolist/api/internal/app"
	"github.com/felipedestro/todolist/api/internal/routes"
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

	router := routes.Setup(application.AuthHandler, application.AuthMiddleware)

	handler := application.SessionManager.LoadAndSave(router)

	addr := fmt.Sprintf(":%d", application.Config.Server.Port)

	log.Printf("Iniciando servidor na porta %d...", application.Config.Server.Port)

	if err = http.ListenAndServe(addr, handler); err != nil {
		log.Printf("erro ao iniciar o servidor: %v", err)
	}
}
