package events

import amqp "github.com/rabbitmq/amqp091-go"

const (
	Exchange = "orders"
	Queue    = "notifications"
)

type Event struct {
	ID      int64  `json:"id"`
	Type    string `json:"type"`
	OrderID int64  `json:"order_id"`
}

// Connect opens a channel and makes sure the exchange and queues exist.
func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, err
	}
	ch, err := conn.Channel()
	if err == nil {
		err = ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil)
	}
	if err == nil {
		_, err = ch.QueueDeclare(Queue+".dead", true, false, false, false, nil)
	}
	if err == nil {
		_, err = ch.QueueDeclare(Queue, true, false, false, false, amqp.Table{
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": Queue + ".dead",
		})
	}
	if err == nil {
		err = ch.QueueBind(Queue, "order.*", Exchange, false, nil)
	}
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	return conn, ch, nil
}
