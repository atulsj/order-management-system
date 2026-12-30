package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	pb "github.com/atulsj/order-management-system/gen/inventorypb"
)

type Item struct {
	ProductID  int64 `json:"product_id"`
	Quantity   int32 `json:"quantity"`
	PriceMinor int64 `json:"price_minor,omitempty"`
}

type Order struct {
	ID         int64  `json:"id"`
	Status     string `json:"status"`
	TotalMinor int64  `json:"total_minor"`
	Items      []Item `json:"items"`
}

var errUnknownProduct = errors.New("product not found")

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	key := r.Header.Get("Idempotency-Key")
	var req struct {
		Items []Item `json:"items"`
	}
	if key == "" || json.NewDecoder(r.Body).Decode(&req) != nil ||
		len(req.Items) == 0 || len(req.Items) > 50 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	slices.SortFunc(req.Items, func(a, b Item) int { return cmp.Compare(a.ProductID, b.ProductID) })
	for i := range req.Items {
		it := &req.Items[i]
		it.PriceMinor = 0 // never trust a price from the client
		if it.ProductID <= 0 || it.Quantity <= 0 || it.Quantity > 1000 ||
			(i > 0 && it.ProductID == req.Items[i-1].ProductID) {
			http.Error(w, "invalid items", http.StatusBadRequest)
			return
		}
	}
	body, _ := json.Marshal(req.Items)
	hash := fmt.Sprintf("%x", sha256.Sum256(body))

	var id int64
	var storedHash string
	find := func() error {
		return db.QueryRow(ctx, `SELECT id, request_hash FROM orders.orders
			WHERE idempotency_key = $1`, key).Scan(&id, &storedHash)
	}
	err := find()
	if errors.Is(err, pgx.ErrNoRows) {
		err = saveOrder(ctx, key, hash, req.Items)
		if errors.Is(err, errUnknownProduct) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err == nil {
			err = find()
		}
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if storedHash != hash {
		http.Error(w, "key used for a different order", http.StatusConflict)
		return
	}
	if err := processOrder(ctx, id); err != nil {
		log.Println(err)
		http.Error(w, "order not completed, retry with the same key", http.StatusServiceUnavailable)
		return
	}
	order, err := loadOrder(ctx, id)
	if err != nil {
		serverError(w, err)
		return
	}
	code := http.StatusCreated
	if order.Status == "FAILED" {
		code = http.StatusConflict
	}
	writeJSON(w, code, order)
}

func saveOrder(ctx context.Context, key, hash string, items []Item) error {
	var ids []int64
	for _, it := range items {
		ids = append(ids, it.ProductID)
	}
	res, err := inventory.GetProducts(ctx, &pb.GetProductsRequest{ProductIds: ids})
	if err != nil {
		return err
	}
	price := map[int64]int64{}
	for _, p := range res.GetProducts() {
		price[p.GetId()] = p.GetPriceMinor()
	}
	var total int64
	for _, it := range items {
		p, ok := price[it.ProductID]
		if !ok {
			return errUnknownProduct
		}
		total += p * int64(it.Quantity)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO orders.orders (idempotency_key, request_hash, total_minor)
		VALUES ($1, $2, $3) ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`,
		key, hash, total).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // another request saved it first
	}
	if err != nil {
		return err
	}
	for _, it := range items {
		if _, err := tx.Exec(ctx, `INSERT INTO orders.order_items VALUES ($1, $2, $3, $4)`,
			id, it.ProductID, it.Quantity, price[it.ProductID]); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func loadOrder(ctx context.Context, id int64) (Order, error) {
	o := Order{ID: id}
	err := db.QueryRow(ctx, `SELECT status, total_minor FROM orders.orders WHERE id = $1`, id).
		Scan(&o.Status, &o.TotalMinor)
	if err != nil {
		return o, err
	}
	rows, err := db.Query(ctx, `SELECT product_id, quantity, price_minor
		FROM orders.order_items WHERE order_id = $1 ORDER BY product_id`, id)
	if err != nil {
		return o, err
	}
	o.Items, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	return o, err
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	order, err := loadOrder(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
