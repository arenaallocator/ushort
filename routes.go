package main

import (
	"github.com/arenaallocator/ushort/db"
	"github.com/go-chi/chi/v5"
)

func ApiRouterr(db *db.Queries) chi.Router {
	h := &Handler{db: db}
	r := chi.NewRouter()
	r.Get("/status", GetStatus)
	r.Post("/shorten", h.ShortenURL)
	r.Get("/{hash}", h.RedirectByHash)
	r.Get("/", h.Home)
	r.Post("/", h.ShortenForm)
	return r
}
