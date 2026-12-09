package service

import (
	"context"
	"github.com/segmentio/kafka-go"
	"log"
	"sync"
	"time"
	"wallet-api/model"
)

type OutboxWorker struct {
	store        WalletRepository
	brokers      []string
	writer       *kafka.Writer
	numOfWorkers int
}

func NewOutboxWorker(store WalletRepository, brokers []string) *OutboxWorker {
	var r *kafka.Writer
	if len(brokers) > 0 && brokers[0] != "" {
		r = &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  "wallet.transfers", // The topic we want to publish to!
			Balancer:               &kafka.Hash{},
			AllowAutoTopicCreation: true,
		}
	}
	return &OutboxWorker{
		store:        store,
		writer:       r,
		numOfWorkers: 5,
	}
}

func (o *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	if o.writer != nil {
		defer o.writer.Close()
	}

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
	if len(pendingEvents) == 0 {
		return
	}

	// Declare buffered channels
	jobs := make(chan model.OutboxEvents, len(pendingEvents))

	// Send jobs into buffered channel for fast processing by goroutine workers
	o.SendJobs(jobs, pendingEvents)

	// Start workers that pull data from channels and write/publish to kafka
	var wg sync.WaitGroup
	for i := 0; i < o.numOfWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Read jobs from channel
			for v := range jobs {
				// Prepare message to write to Kafka
				msg := kafka.Message{
					Key:   []byte(v.AggregateID),
					Value: v.Payload,
					Time:  time.Now(),
				}

				if o.writer != nil {
					// Write to kafka
					if err := o.writer.WriteMessages(ctx, msg); err != nil {
						log.Println("error writing to kafka:", err)
						continue
					}
				} else {
					log.Printf("[CLOUD OUTBOX] Event %s dispatched!", v.AggregateID)
				}
				// Mark the successful events written to kafka as processed
				if err := o.store.MarkOutboxEventProcessed(ctx, v.ID, v.AggregateID); err != nil {
					log.Println("error marking event as processed:", err)
				} else {
					log.Printf("🚀 [KAFKA STREAMED] Event %s published & marked PROCESSED!", v.AggregateID)
				}
			}
		}()
	}
	wg.Wait()
}

func (o *OutboxWorker) SendJobs(sendJobs chan<- model.OutboxEvents, data []model.OutboxEvents) {
	// Close the channel once the workers have stopped sending data to it
	defer close(sendJobs)
	for _, pending := range data {
		sendJobs <- pending
	}
}
