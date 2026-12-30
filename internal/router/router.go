package router

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

type Router struct {
	mux         *http.ServeMux
	prefix      string
	middlewares []Middleware
}

func New() *Router {
	return &Router{
		mux: http.NewServeMux(),
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

func (r *Router) Handle(method string, path string, handler http.HandlerFunc, middlewares ...Middleware) {
	pattern := method + " " + r.prefix + path

	var finalHandler http.Handler = handler

	allMiddlewares := append(slices.Clone(r.middlewares), middlewares...)

	for _, middleware := range slices.Backward(allMiddlewares) {
		finalHandler = middleware(finalHandler)
	}

	r.mux.Handle(pattern, finalHandler)
}

func (r *Router) Get(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(http.MethodGet, path, handler, middlewares...)
}

func (r *Router) Post(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(http.MethodPost, path, handler, middlewares...)
}

func (r *Router) Put(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(http.MethodPut, path, handler, middlewares...)
}

func (r *Router) Patch(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(http.MethodPatch, path, handler, middlewares...)
}

func (r *Router) Delete(path string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(http.MethodDelete, path, handler, middlewares...)
}

func (r *Router) Group(prefix string, middlewares ...Middleware) *Router {
	return &Router{
		mux:         r.mux,
		prefix:      r.prefix + prefix,
		middlewares: append(slices.Clone(r.middlewares), middlewares...),
	}
}
