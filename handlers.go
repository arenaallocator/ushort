package main

import (
	"encoding/json"
	"net/http"
	"net/url"
)

type ShortenURLRequest struct {
	URL string `json:"url"`
}

func ShortenURL(w http.ResponseWriter, req *http.Request) {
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

	WriteJson(w, req, http.StatusCreated, map[string]string{
		"url": url.Host,
	})
}

func GetStatus(w http.ResponseWriter, req *http.Request) {
	WriteJson(w, req, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
