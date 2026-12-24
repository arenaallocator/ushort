package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"uuid"

	"github.com/arenaallocator/ushort/db"
)

type Handler struct {
	db *db.Queries
}

type ShortenURLRequest struct {
	URL string `json:"url"`
}

func (h *Handler) ShortenURL(w http.ResponseWriter, req *http.Request) {
	data := &ShortenURLRequest{}
	if err := json.NewDecoder(req.Body).Decode(data); err != nil {
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Validation Failed",
			Status:   http.StatusUnprocessableEntity,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/parse",
					Detail:  err.Error(),
				},
			},
		})
		return
	}

	url, err := url.ParseRequestURI(data.URL)
	if err != nil {
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Validation Failed",
			Status:   http.StatusUnprocessableEntity,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/parse-url",
					Detail:  err.Error(),
				},
			},
		})
		return
	}

	if url.Host == "" {
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Validation Failed",
			Status:   http.StatusUnprocessableEntity,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/url",
					Detail:  "url field is required",
				},
			},
		})

	}

	code := rand.Text()[:8]
	row, err := h.db.CreateUrl(r.Content(), db.CreateUrlParams{
		ID:   uuid.NewV4().String(),
		Url:  url.String(),
		Hash: code,
	})
	if err != nil {
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Url creation failed",
			Detail:   fmt.Sprintf("failed to create url: %v", err),
			Status:   http.StatusInternalServerError,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/url",
					Detail:  "Failed to create url",
				},
			},
		})
	}

	WriteJson(w, req, http.StatusCreated, map[string]string{
		"hash": row.Hash,
	})
}

func GetStatus(w http.ResponseWriter, req *http.Request) {
	WriteJson(w, req, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
