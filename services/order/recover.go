package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func recoverPending() {
	for range time.Tick(10 * time.Second) {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		rows, err := db.Query(ctx, `SELECT id FROM orders.orders
			WHERE status = 'PENDING' AND created_at < now() - interval '30 seconds'
			ORDER BY id LIMIT 20`)
		if err == nil {
			var ids []int64
			ids, err = pgx.CollectRows(rows, pgx.RowTo[int64])
			for _, id := range ids {
				if err := processOrder(ctx, id); err != nil {
					log.Println("recover order", id, err)
				}
			}
		}
		if err != nil {
			log.Println("recovery:", err)
		}
		cancel()
	}
}
