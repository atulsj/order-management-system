package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/atulsj/order-management-system/gen/inventorypb"
)

var (
	db        *pgxpool.Pool
	inventory pb.InventoryServiceClient
)

func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	conn, err := grpc.NewClient(os.Getenv("INVENTORY_ADDR"),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	inventory = pb.NewInventoryServiceClient(conn)
	initPayments()

	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	http.HandleFunc("POST /v1/orders", createOrder)
	http.HandleFunc("GET /v1/orders/{id}", getOrder)
	http.HandleFunc("POST /v1/orders/{id}/cancel", cancelOrder)
	http.HandleFunc("GET /v1/orders", listOrders)
	go recoverPending()
	go publishEvents()
	log.Println("order listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

