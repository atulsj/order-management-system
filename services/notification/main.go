package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/atulsj/order-management-system/pkg/events"
)

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	for {
		log.Println("consumer:", consume(db))
		time.Sleep(3 * time.Second)
	}
}

func consume(db *pgxpool.Pool) error {
	conn, ch, err := events.Connect(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}
	msgs, err := ch.Consume(events.Queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for m := range msgs {
		var e events.Event
		if json.Unmarshal(m.Body, &e) != nil || e.ID == 0 {
			m.Nack(false, false) // bad message: dead-letter it
			continue
		}
		if err := notify(db, e); err != nil {
			log.Println(err)
			time.Sleep(2 * time.Second)
			m.Nack(false, true) // try again
			continue
		}
		m.Ack(false)
	}
	return nil
}

func notify(db *pgxpool.Pool, e events.Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `INSERT INTO notifications.processed VALUES ($1)
		ON CONFLICT DO NOTHING`, e.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 { // skip duplicates
		log.Printf("mock email: order %d, %s", e.OrderID, e.Type)
	}
	return tx.Commit(ctx)
}
