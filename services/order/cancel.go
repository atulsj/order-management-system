package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	pb "github.com/atulsj/order-management-system/gen/inventorypb"
)

// Mock refund: always succeeds.
func refund(ctx context.Context, ref string, amount int64) error { return nil }

func cancelOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback(ctx)

	var state string
	var total int64
	err = tx.QueryRow(ctx, `SELECT status, total_minor FROM orders.orders
		WHERE id = $1 FOR UPDATE`, id).Scan(&state, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	switch state {
	case "CONFIRMED":
		ref := fmt.Sprintf("order-%d", id)
		if _, err := inventory.ReleaseStock(ctx, &pb.ReleaseStockRequest{OrderId: ref}); err != nil {
			serverError(w, err)
			return
		}
		if err := refund(ctx, ref, total); err != nil {
			serverError(w, err)
			return
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders.orders SET status = 'CANCELLED' WHERE id = $1`, id); err != nil {
			serverError(w, err)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			serverError(w, err)
			return
		}
	case "CANCELLED": // safe to repeat
		tx.Rollback(ctx)
	default:
		http.Error(w, "cannot cancel an order that is "+state, http.StatusConflict)
		return
	}

	order, err := loadOrder(ctx, id)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
