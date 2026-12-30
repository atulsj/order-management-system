package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

func updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	// Pointers show which fields the client actually sent.
	var req struct {
		Name       *string `json:"name"`
		PriceMinor *int64  `json:"price_minor"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields() // stock can't be changed here
	if dec.Decode(&req) != nil ||
		(req.Name == nil && req.PriceMinor == nil) ||
		(req.Name != nil && *req.Name == "") ||
		(req.PriceMinor != nil && *req.PriceMinor <= 0) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var p Product
	err = db.QueryRow(r.Context(), `UPDATE inventory.products
		SET name = COALESCE($2, name), price_minor = COALESCE($3, price_minor)
		WHERE id = $1
		RETURNING id, sku, name, price_minor, available`,
		id, req.Name, req.PriceMinor).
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
