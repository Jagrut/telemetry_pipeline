package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/telemetry/service/internal/config"
	"github.com/telemetry/service/internal/models"
	"github.com/telemetry/service/internal/storage"
	pb "github.com/telemetry/service/pkg/proto"
)

type Collector struct {
	cfg        *config.Config
	client     pb.MessageQueueClient
	storage    storage.Storage
	collectorID string
}

func NewCollector(cfg *config.Config) (*Collector, error) {
	// Connect to queue service
	conn, err := grpc.Dial(cfg.QueueAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(10*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to queue: %w", err)
	}

	client := pb.NewMessageQueueClient(conn)

	// Initialize storage
	store, err := storage.NewPostgresStorage(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage: %w", err)
	}

	// Initialize database schema
	if err := store.Initialize(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	return &Collector{
		cfg:        cfg,
		client:     client,
		storage:    store,
		collectorID: cfg.ComponentID,
	}, nil
}

func (c *Collector) Start(ctx context.Context) error {
	log.Printf("Collector %s started", c.collectorID)

	ticker := time.NewTicker(1 * time.Second) // Poll every second
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := c.processMessages(ctx); err != nil {
				log.Printf("Error processing messages: %v", err)
			}
		}
	}
}

func (c *Collector) processMessages(ctx context.Context) error {
	// Consume messages from queue
	resp, err := c.client.Consume(ctx, &pb.ConsumeRequest{
		ConsumerId: c.collectorID,
		BatchSize:  int32(c.cfg.BatchSize),
	})
	if err != nil {
		return fmt.Errorf("failed to consume: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("consume failed: %s", resp.Error)
	}

	if len(resp.Messages) == 0 {
		return nil // No messages available
	}

	// Convert to models and save
	data := make([]*models.TelemetryData, 0, len(resp.Messages))
	messageIDs := make([]string, 0, len(resp.Messages))

	for _, msg := range resp.Messages {
		// Log detailed GPU info for each message (like streamer does)
		log.Printf("[%s] Received message: ID=%s, GPU_ID=%s, UUID=%s, Model=%s, Host=%s, Metric=%s, Value=%s, Timestamp=%s",
			c.collectorID,
			msg.Id,
			msg.GpuId,
			msg.Uuid,
			msg.ModelName,
			msg.Hostname,
			msg.MetricName,
			msg.Value,
			msg.Datatimestamp,
		)

		data = append(data, &models.TelemetryData{
			ID:            msg.Id,
			DataTimestamp: msg.Datatimestamp,
			MetricName:    msg.MetricName,
			GPUID:         msg.GpuId,
			Device:        msg.Device,
			UUID:          msg.Uuid,
			ModelName:     msg.ModelName,
			Hostname:      msg.Hostname,
			Container:     msg.Container,
			Pod:           msg.Pod,
			Namespace:     msg.Namespace,
			Value:         msg.Value,
			LabelsRaw:     msg.LabelsRaw,
			ProcessedAt:   time.Unix(0, msg.ProcessedAt),
		})
		messageIDs = append(messageIDs, msg.Id)
	}

	// Save batch to database
	log.Printf("[%s] Saving batch of %d messages to database...", c.collectorID, len(data))
	if err := c.storage.SaveBatch(ctx, data); err != nil {
		// Log failed messages for debugging - these will be reassigned after ack timeout
		log.Printf("[%s] ERROR: Failed to save batch to database: %v", c.collectorID, err)
		for _, msg := range resp.Messages {
			log.Printf("[%s] FAILED_WRITE: ID=%s, GPU=%s, UUID=%s - will be reassigned after ack timeout",
				c.collectorID, msg.Id, msg.GpuId, msg.Uuid)
		}
		return err
	}

	log.Printf("[%s] SUCCESS: Saved %d telemetry entries to database", c.collectorID, len(data))

	// Acknowledge messages
	ackResp, err := c.client.Acknowledge(ctx, &pb.AckRequest{
		ConsumerId: c.collectorID,
		MessageIds: messageIDs,
	})
	if err != nil {
		log.Printf("[%s] ERROR: Failed to acknowledge %d messages: %v", c.collectorID, len(messageIDs), err)
		return fmt.Errorf("failed to acknowledge: %w", err)
	}

	if !ackResp.Success {
		log.Printf("[%s] ERROR: Acknowledge rejected: %s", c.collectorID, ackResp.Error)
		return fmt.Errorf("acknowledge failed: %s", ackResp.Error)
	}

	log.Printf("[%s] ACK: Acknowledged %d messages", c.collectorID, len(messageIDs))

	return nil
}

func (c *Collector) Close() error {
	return c.storage.Close()
}

func main() {
	cfg := config.LoadConfig()

	log.Printf("Starting Telemetry Collector...")
	log.Printf("Collector ID: %s", cfg.ComponentID)
	log.Printf("Queue Address: %s", cfg.QueueAddr)
	log.Printf("Database: %s", cfg.DatabaseURL)

	collector, err := NewCollector(cfg)
	if err != nil {
		log.Fatalf("Failed to create collector: %v", err)
	}
	defer collector.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start collecting in goroutine
	go func() {
		if err := collector.Start(ctx); err != nil {
			if err != context.Canceled {
				log.Printf("Collector error: %v", err)
			}
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel()
	time.Sleep(2 * time.Second)
	log.Println("Collector stopped")
}