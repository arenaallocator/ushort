package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"net/http"

	"github.com/arenaallocator/ushort/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:embed schema.sql
var ddl string

func main() {
	ctx := context.Background()
	conn, err := sql.Open("sqlite", "memory:")
	if err != nil {
		log.Fatalf("Failed to open a database connection: %v", err)
	}
	if _, err := conn.ExecContext(ctx, ddl); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	queries := db.New(conn)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Mount("/api", ApiRouterr(queries))

	err := chi.Walk(r, func(method, route string, handler http.Handler, middleware ...func(http.Handler) http.Handler) error {
		println(route, method)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	http.ListenAndServe(":3000", r)
}
