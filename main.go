package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Mount("/api", ApiRouterr())
	err := chi.Walk(r, func(method, route string, handler http.Handler, middleware ...func(http.Handler) http.Handler) error {
		println(route, method)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	http.ListenAndServe(":3000", r)
}
