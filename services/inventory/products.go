package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Product struct {
	ID         int64  `json:"id"`
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	PriceMinor int64  `json:"price_minor"`
	Available  int32  `json:"available"`
}

const selectProduct = `SELECT id, sku, name, price_minor, available FROM inventory.products`

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil ||
		p.SKU == "" || p.Name == "" || p.PriceMinor <= 0 || p.Available < 0 {
		http.Error(w, "invalid product", http.StatusBadRequest)
		return
	}
	err := db.QueryRow(r.Context(),
		`INSERT INTO inventory.products (sku, name, price_minor, available)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		p.SKU, p.Name, p.PriceMinor, p.Available).Scan(&p.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		http.Error(w, "sku already exists", http.StatusConflict)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(r.Context(), selectProduct+` ORDER BY id LIMIT 100`)
	if err != nil {
		serverError(w, err)
		return
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Product])
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var p Product
	err = db.QueryRow(r.Context(), selectProduct+` WHERE id = $1`, id).
		Scan(&p.ID, &p.SKU, &p.Name, &p.PriceMinor, &p.Available)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
