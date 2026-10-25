package service

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
)

type TransferEventPayload struct {
	SenderWallet   string `json:"sender_waller"`
	ReceiverWallet string `json:"receiver_wallet"`
	Amount         int    `json:"amount"`
	Reference      string `json:"reference"`
	Timestamp      string `json:"time_stamp"`
}

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    "wallet.transfers",           // The exact topic our Outbox Worker publishes to!
		GroupID:  "notification-service-group", // The bookmark!
		MinBytes: 10e3,                         // 10KB
		MaxBytes: 10e6,                         // 10MB
	})
	return &Consumer{
		reader: reader,
	}
}

func (c *Consumer) Start(ctx context.Context) {
	defer c.reader.Close()
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if err == ctx.Err() {
				log.Println("error kafka client is shutting down:", err)
			}
			log.Println("error reading from Kafka client:", err)
			continue
		}
		// Convert the json to golang type
		var payload TransferEventPayload
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			log.Println("error unmarshalling the json to golang type:", err)
		}
		// 🚀 TRIGGER NOTIFICATIONS!
		log.Printf("📱 [SMS ALERT] Wallet %s was credited with %d!", payload.ReceiverWallet, payload.Amount)
		log.Printf("📧 [EMAIL RECEIPT] Sent transfer receipt for Ref: %s to Sender!", payload.Reference)

	}
}
