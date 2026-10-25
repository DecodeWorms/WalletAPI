package service

import (
	"context"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

type OutboxWorker struct {
	store   WalletRepository
	brokers []string
	writer  *kafka.Writer
}

func NewOutboxWorker(store WalletRepository, brokers []string) *OutboxWorker {
	r := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  "wallet.transfers", // The topic we want to publish to!
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
	return &OutboxWorker{
		store:  store,
		writer: r,
	}
}

func (o *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	defer o.writer.Close()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			o.ProcessEvents(ctx)
		}
	}
}

func (o *OutboxWorker) ProcessEvents(ctx context.Context) {
	// Get pending outbox event with limit 50
	pendingEvents, err := o.store.GetPendingOutboxEvent(ctx, 50)
	if err != nil {
		log.Println("error:", err)
		return
	}

	// Mark each of the pending event as processed
	for _, v := range pendingEvents {
		// Build Kafka message
		msg := kafka.Message{
			Key:   []byte(v.AggregateID),
			Value: v.Payload,
			Time:  time.Now(),
		}

		// Write to kafka
		if err := o.writer.WriteMessages(ctx, msg); err != nil {
			log.Println("error writing to kafka:", err)
			continue
		}
		if err := o.store.MarkOutboxEventProcessed(ctx, v.ID); err != nil {
			log.Println("error marking event as processed:", err)
		} else {
			log.Printf("🚀 [KAFKA STREAMED] Event %s published & marked PROCESSED!", v.AggregateID)
		}
	}
}
