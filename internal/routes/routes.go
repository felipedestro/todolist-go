package routes

import (
	"github.com/felipedestro/todolist/api/internal/router"
)

type Module interface {
	Register(r *router.Router)
}

func Setup(modules ...Module) *router.Router {
	r := router.New()

	api := r.Group("/api")

	for _, module := range modules {
		module.Register(api)
	}

	return r
}
