package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/internal/mq"
	"media-pipeline/model"
)

func main() {
	file := flag.String("file", "keynote.mp4", "назва вхідного файлу")
	res := flag.String("res", "1080p", "цільова роздільна здатність")
	count := flag.Int("count", 1, "кількість коректних завдань")
	bad := flag.Bool("bad", false, "додатково надіслати пошкоджене повідомлення (для DLQ)")
	flag.Parse()

	conn, err := amqp.Dial(mq.URL())
	if err != nil {
		log.Fatalf("[PRODUCER] connect: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[PRODUCER] channel: %v", err)
	}
	defer ch.Close()

	if err := mq.Setup(ch); err != nil {
		log.Fatalf("[PRODUCER] setup: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	publish := func(id string, body []byte) {
		err := ch.PublishWithContext(ctx, "", mq.QueueName, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    id,
			Timestamp:    time.Now(),
			Body:         body,
		})
		if err != nil {
			log.Fatalf("[PRODUCER] publish: %v", err)
		}
	}

	for i := 1; i <= *count; i++ {
		task := model.VideoTask{
			ID:         uuid.NewString(),
			Filename:   fmt.Sprintf("%d_%s", i, *file),
			Resolution: *res,
			CreatedAt:  time.Now(),
		}
		body, _ := json.Marshal(task)
		publish(task.ID, body)
		log.Printf("[PRODUCER] Published task ID=%s Filename=%q Res=%q", task.ID, task.Filename, task.Resolution)
	}

	if *bad {
		publish("bad-task-payload", []byte(`{"id": "broken", "filename": `))
		log.Println("[PRODUCER] Published malformed payload (ID=bad-task-payload)")
	}
}
