package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func ApiRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("hello"))
	})
	return r
}
