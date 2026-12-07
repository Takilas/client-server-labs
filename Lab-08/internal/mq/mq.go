// Package mq містить спільні константи та оголошення топології RabbitMQ.
// Producer і Worker використовують одну функцію Setup, щоб параметри черги
// збігались (інакше брокер поверне PRECONDITION_FAILED).
package mq

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	QueueName    = "video_tasks"
	DLXName      = "tasks_dlx"
	DLQName      = "video_tasks_dlq"
	DLRoutingKey = "dead_letter"
)

// URL повертає адресу брокера (змінна AMQP_URL або значення за замовчуванням).
func URL() string {
	if u := os.Getenv("AMQP_URL"); u != "" {
		return u
	}
	return "amqp://guest:guest@localhost:5672/"
}

// Setup оголошує DLX, чергу помилок, зв'язку та основну чергу.
func Setup(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(DLXName, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(DLQName, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(DLQName, DLRoutingKey, DLXName, false, nil); err != nil {
		return err
	}
	_, err := ch.QueueDeclare(QueueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    DLXName,
		"x-dead-letter-routing-key": DLRoutingKey,
	})
	return err
}
