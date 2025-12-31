package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

type Text struct {
	Item_id string
	Text    string
}

func main() {
	queue := "product_inventory"
	text := Text{
		Item_id: "macbook",
		Text:    "This is a sample message to send receiver to check the ordered Item Aavailablility",
	}

	conn, err := amqp.Dial("amqp://localhost")
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("failed to open a channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		queue,
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatalf("failed to declare a queue: %v", err)
	}

	bytes, err := json.Marshal(text)
	if err != nil {
		fmt.Println("Erro ao converter:", err)
		return
	}

	err = ch.Publish(
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        bytes,
		},
	)
	if err != nil {
		log.Fatalf("failed to publish a message: %v", err)
	}

	log.Printf("message sent: %v", text)
}
