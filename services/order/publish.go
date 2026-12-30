package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/atulsj/order-management-system/pkg/events"
)

func publishEvents() {
	for {
		log.Println("publisher:", runPublisher())
		time.Sleep(3 * time.Second)
	}
}

func runPublisher() error {
	conn, ch, err := events.Connect(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := ch.Confirm(false); err != nil {
		return err
	}
	for {
		if err := publishBatch(ch); err != nil {
			return err
		}
		time.Sleep(time.Second)
	}
}

func publishBatch(ch *amqp.Channel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := db.Query(ctx, `SELECT id, event_type, order_id FROM orders.outbox
		WHERE published_at IS NULL ORDER BY id LIMIT 50`)
	if err != nil {
		return err
	}
	batch, err := pgx.CollectRows(rows, pgx.RowToStructByPos[events.Event])
	if err != nil {
		return err
	}
	for _, e := range batch {
		body, _ := json.Marshal(e)
		confirm, err := ch.PublishWithDeferredConfirmWithContext(ctx,
			events.Exchange, e.Type, false, false, amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Body:         body,
			})
		if err != nil {
			return err
		}
		ok, err := confirm.WaitContext(ctx)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("broker rejected event")
		}
		if _, err := db.Exec(ctx,
			`UPDATE orders.outbox SET published_at = now() WHERE id = $1`, e.ID); err != nil {
			return err
		}
	}
	return nil
}
