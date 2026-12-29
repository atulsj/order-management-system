package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
)

func adjustStock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	key := r.Header.Get("Idempotency-Key")
	var body struct {
		Delta int32 `json:"delta"`
	}
	if err != nil || key == "" ||
		json.NewDecoder(r.Body).Decode(&body) != nil || body.Delta == 0 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `INSERT INTO inventory.stock_adjustments
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, key, id, body.Delta)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	if tag.RowsAffected() == 0 { // key already used
		var same bool
		err = tx.QueryRow(ctx, `SELECT product_id = $2 AND delta = $3
			FROM inventory.stock_adjustments WHERE idempotency_key = $1`,
			key, id, body.Delta).Scan(&same)
		if err != nil {
			serverError(w, err)
		} else if !same {
			http.Error(w, "key used for a different request", http.StatusConflict)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
		return
	}

	tag, err = tx.Exec(ctx, `UPDATE inventory.products SET available = available + $2
		WHERE id = $1 AND available + $2 >= 0`, id, body.Delta)
	if err != nil {
		serverError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "not enough stock", http.StatusConflict)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
