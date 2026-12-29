package main

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
)

type Item struct {
	ProductID int64
	Quantity  int32
}

var (
	ErrNoStock  = errors.New("not enough stock")
	ErrConflict = errors.New("reservation conflicts with an earlier one")
)

// Same lock order everywhere helps avoid deadlocks.
func byProduct(a, b Item) int { return cmp.Compare(a.ProductID, b.ProductID) }

func reserveStock(ctx context.Context, orderID string, items []Item) error {
	items = slices.Clone(items)
	slices.SortFunc(items, byProduct)

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, it := range items {
		tag, err := tx.Exec(ctx, `INSERT INTO inventory.reservations
			(order_id, product_id, quantity) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, orderID, it.ProductID, it.Quantity)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 { // retry of an earlier request
			var same bool
			err = tx.QueryRow(ctx, `SELECT status = 'RESERVED' AND quantity = $3
				FROM inventory.reservations WHERE order_id = $1 AND product_id = $2`,
				orderID, it.ProductID, it.Quantity).Scan(&same)
			if err != nil {
				return err
			}
			if !same {
				return ErrConflict
			}
			continue
		}
		tag, err = tx.Exec(ctx, `UPDATE inventory.products SET available = available - $2
			WHERE id = $1 AND available >= $2`, it.ProductID, it.Quantity)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNoStock
		}
	}
	return tx.Commit(ctx)
}

func releaseStock(ctx context.Context, orderID string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `UPDATE inventory.reservations SET status = 'RELEASED'
		WHERE order_id = $1 AND status = 'RESERVED'
		RETURNING product_id, quantity`, orderID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	if err != nil {
		return err
	}
	slices.SortFunc(items, byProduct)

	for _, it := range items {
		if _, err := tx.Exec(ctx, `UPDATE inventory.products
			SET available = available + $2 WHERE id = $1`,
			it.ProductID, it.Quantity); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
