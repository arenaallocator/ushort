package main

import (
	"github.com/go-chi/chi/v5"
)

func ApiRouterr() chi.Router {
	r := chi.NewRouter()
	r.Get("/status", GetStatus)
	r.Post("/shorten", ShortenURL)
	return r
}
