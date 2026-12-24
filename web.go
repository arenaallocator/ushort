package main

import (
	"crypto/rand"
	"embed"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"uuid"

	"github.com/arenaallocator/ushort/db"
)

//go:embed templates/index.html
var files embed.FS
var page = template.Must(template.ParseFS(files, "templates/index.html"))

type PageData struct {
	Host  string
	Hash  string
	Error string
}

func (h *Handler) Home(w http.ResponseWriter, req *http.Request) {
	page.Execute(w, PageData{})
}

func (h *Handler) ShortenForm(w http.ResponseWriter, req *http.Request) {
	u, err := url.ParseRequestURI(req.FormValue("url"))
	if err != nil {
		page.Execute(w, PageData{Error: "enter a valid url"})
		return
	}

	row, err := h.db.CreateUrl(req.Context(), db.CreateUrlParams{
		ID:   uuid.NewV4().String(),
		Url:  u.String(),
		Hash: rand.Text()[:8],
	})

	if err != nil {
		log.Printf("create url: %v", err)
		page.Execute(w, PageData{Error: "failed to shorten url"})
		return
	}

	page.Execute(w, PageData{Host: req.Host, Hash: row.Hash})
}
