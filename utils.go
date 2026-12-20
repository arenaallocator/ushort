package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorResponsePayload struct {
	Title      string `json:"title"`
	StatusCode int    `json:"status_code"`
	Detail     string `json:"detail,omitempty"`
	Instance   string `json:"instance,omitempty"`

	Errors []ErrorsFields `json:"errors"`
}

type ErrorsFields struct {
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

func WriteError(w http.ResponseWriter, req *http.Request, err ErrorResponsePayload) {
	if err.Title == "" {
		err.Title = http.StatusText(err.StatusCode)
	}

	err.Instance = req.URL.Path
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.StatusCode)
	if err := json.NewEncoder(w).Encode(err); err != nil {
		log.Printf("failed to encode error response: %v\n", err)
	}
}

func WriteJson(w http.ResponseWriter, req *http.Request, code int, i interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(i); err != nil {
		log.Printf("Failed to encore response json: %v\n", err)
	}
}
