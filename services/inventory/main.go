package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	http.HandleFunc("POST /v1/products", createProduct)
	http.HandleFunc("GET /v1/products", listProducts)
	http.HandleFunc("GET /v1/products/{id}", getProduct)
        http.HandleFunc("POST /v1/products/{id}/stock", adjustStock)
	http.HandleFunc("PATCH /v1/products/{id}", updateProduct)
        startGRPC()

	log.Println("inventory listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
