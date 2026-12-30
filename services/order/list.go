package main

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

type OrderSummary struct {
	ID         int64     `json:"id"`
	Status     string    `json:"status"`
	TotalMinor int64     `json:"total_minor"`
	CreatedAt  time.Time `json:"created_at"`
}

// Newest first. For the next page, pass the last ID as ?before=
func listOrders(w http.ResponseWriter, r *http.Request) {
	before := int64(math.MaxInt64)
	if s := r.URL.Query().Get("before"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n <= 0 {
			http.Error(w, "invalid before", http.StatusBadRequest)
			return
		}
		before = n
	}
	rows, err := db.Query(r.Context(), `SELECT id, status, total_minor, created_at
		FROM orders.orders WHERE id < $1 ORDER BY id DESC LIMIT 20`, before)
	if err != nil {
		serverError(w, err)
		return
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByPos[OrderSummary])
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}
