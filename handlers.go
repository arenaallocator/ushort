package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"uuid"

	"github.com/arenaallocator/ushort/db"
	"github.com/go-chi/chi/v5"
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
		return
	}

	code := rand.Text()[:8]
	row, err := h.db.CreateUrl(req.Context(), db.CreateUrlParams{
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
		return
	}

	WriteJson(w, req, http.StatusCreated, map[string]string{
		"hash": row.Hash,
	})
}

func (h *Handler) RedirectByHash(w http.ResponseWriter, req *http.Request) {
	code := chi.URLParam(req, "hash")
	if code == "" {
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Validation Failed",
			Status:   http.StatusUnprocessableEntity,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/hash",
					Detail:  "hash parameteris required",
				},
			},
		})
		return
	}
	row, err := h.db.GetUrlByhash(req.Context(), code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			WriteError(w, req, ErrorResponsePayload{
				Title:    "No url with the hash exists",
				Detail:   fmt.Sprintf("failed to fetch url matching hash: %v, err: %v", code, err),
				Status:   http.StatusUnprocessableEntity,
				Instance: req.URL.Path,
				Errors: []ErrorsFields{
					{
						Pointer: "/hash",
						Detail:  "No url with hash exists",
					},
				},
			})
			return
		}
		WriteError(w, req, ErrorResponsePayload{
			Title:    "Failed to get url by hash",
			Detail:   fmt.Sprintf("failed to fetch url: %v", err),
			Status:   http.StatusInternalServerError,
			Instance: req.URL.Path,
			Errors: []ErrorsFields{
				{
					Pointer: "/hash",
					Detail:  "failed to get hash",
				},
			},
		})
		return
	}

	http.Redirect(w, req, row.Url, http.StatusFound)
}

func GetStatus(w http.ResponseWriter, req *http.Request) {
	WriteJson(w, req, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
