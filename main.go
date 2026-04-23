package main

import (
	"context"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

func main() {
	topic := "test-topic"
	address := "localhost:9094"

	writer := &kafka.Writer{
		Addr:                   kafka.TCP(address),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}

	err := writer.WriteMessages(context.Background(),
		kafka.Message{
			Value: []byte("Hello, kafka!"),
		})
	if err != nil {
		log.Fatal("failed to write", err)

	}
	fmt.Println("Message sent!")

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{address},
		Topic:   topic,
		GroupID: "test-group",
	})

	msg, err := reader.ReadMessage(context.Background())
	if err != nil {
		log.Fatal("Failed to read:", err)
	}
	fmt.Printf("Yeah! Read the message: %s\n", string(msg.Value))
}
