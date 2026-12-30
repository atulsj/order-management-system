package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/atulsj/order-management-system/gen/inventorypb"
)

// Mock payment: always succeeds.
func charge(ctx context.Context, ref string, amount int64) error { return nil }

func processOrder(ctx context.Context, id int64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var state string
	var total int64
	err = tx.QueryRow(ctx, `SELECT status, total_minor FROM orders.orders
		WHERE id = $1 FOR UPDATE`, id).Scan(&state, &total)
	if err != nil || state != "PENDING" {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT product_id, quantity, price_minor
		FROM orders.order_items WHERE order_id = $1`, id)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	if err != nil {
		return err
	}
	ref := fmt.Sprintf("order-%d", id)
	req := &pb.ReserveStockRequest{OrderId: ref}
	for _, it := range items {
		req.Items = append(req.Items, &pb.Item{ProductId: it.ProductID, Quantity: it.Quantity})
	}

	state = "CONFIRMED"
	_, err = inventory.ReserveStock(ctx, req)
	switch status.Code(err) {
	case codes.OK:
		if err := charge(ctx, ref, total); err != nil {
			return err
		}
	case codes.FailedPrecondition, codes.NotFound:
		state = "FAILED"
	default:
		return err // unknown outcome: stay PENDING
	}
	if _, err := tx.Exec(ctx, `UPDATE orders.orders SET status = $2 WHERE id = $1`, id, state); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
