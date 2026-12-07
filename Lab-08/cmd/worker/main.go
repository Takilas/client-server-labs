package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/internal/mq"
	"media-pipeline/model"
)

const (
	prefetchCount = 3
	workerCount   = 3
	consumerTag   = "media-worker"
)

func main() {
	url := mq.URL()
	log.Printf("[WORKER] Connecting to RabbitMQ at %s...", url)
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("[WORKER] connect: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[WORKER] channel: %v", err)
	}
	defer ch.Close()

	log.Println("[WORKER] Successfully connected. Declaring queues and DLX binding...")
	if err := mq.Setup(ch); err != nil {
		log.Fatalf("[WORKER] setup: %v", err)
	}
	if err := ch.Qos(prefetchCount, 0, false); err != nil {
		log.Fatalf("[WORKER] qos: %v", err)
	}

	// autoAck = false: підтвердження відправляємо вручну
	msgs, err := ch.Consume(mq.QueueName, consumerTag, false, false, false, false, nil)
	if err != nil {
		log.Fatalf("[WORKER] consume: %v", err)
	}

	log.Printf("[WORKER] Starting Worker Pool with %d concurrent goroutines (QoS Prefetch=%d)...", workerCount, prefetchCount)

	var wg sync.WaitGroup
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for msg := range msgs { // завершується, коли канал доставки закрито
				handle(id, msg)
			}
		}(i)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		log.Println("[WORKER] Shutdown signal received: stop consuming, waiting for active tasks...")
		// Припиняємо отримання нових повідомлень; вже доставлені — доопрацьовуються.
		if err := ch.Cancel(consumerTag, false); err != nil {
			log.Printf("[WORKER] cancel: %v", err)
		}
		<-done
		log.Println("[WORKER] All goroutines finished. Bye.")
	case <-done:
		log.Println("[WORKER] Delivery channel closed (connection lost). Exiting.")
	}
}

func handle(id int, msg amqp.Delivery) {
	var task model.VideoTask
	if err := json.Unmarshal(msg.Body, &task); err != nil {
		log.Printf("[WORKER-%d] Received task ID=%s (Malformed payload detected)", id, msg.MessageId)
		log.Printf("[WORKER-%d] [ERROR] Unmarshaling failed: %v -> Sending NACK (requeue=false) to DLX", id, err)
		_ = msg.Nack(false, false)
		return
	}

	log.Printf("[WORKER-%d] Received task ID=%s Filename=%q Res=%q", id, task.ID, task.Filename, task.Resolution)

	if !task.Valid() {
		log.Printf("[WORKER-%d] [ERROR] Invalid task ID=%s (unsupported resolution or empty fields) -> Sending NACK (requeue=false) to DLX", id, task.ID)
		_ = msg.Nack(false, false)
		return
	}

	time.Sleep(1 * time.Second) // імітація обробки відео

	if err := msg.Ack(false); err != nil {
		log.Printf("[WORKER-%d] [ERROR] ack failed: %v", id, err)
		return
	}
	log.Printf("[WORKER-%d] [DONE] Task ID=%s processed successfully -> Sending ACK", id, task.ID)
}
