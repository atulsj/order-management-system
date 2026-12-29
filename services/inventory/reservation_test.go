package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNoOverselling(t *testing.T) {
	ctx := context.Background()
	var err error
	if db, err = pgxpool.New(ctx, os.Getenv("DATABASE_URL")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	run := fmt.Sprint(time.Now().UnixNano())
	var id int64
	err = db.QueryRow(ctx, `INSERT INTO inventory.products
		(sku, name, price_minor, available) VALUES ($1, 'test', 100, 100)
		RETURNING id`, "TEST-"+run).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}

	var ok atomic.Int32
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := reserveStock(ctx, fmt.Sprintf("%s-%d", run, i), []Item{{id, 1}})
			if err == nil {
				ok.Add(1)
			} else if !errors.Is(err, ErrNoStock) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	var left int
	err = db.QueryRow(ctx,
		`SELECT available FROM inventory.products WHERE id = $1`, id).Scan(&left)
	if err != nil {
		t.Fatal(err)
	}
	if ok.Load() != 100 || left != 0 {
		t.Fatalf("succeeded=%d left=%d", ok.Load(), left)
	}
}
