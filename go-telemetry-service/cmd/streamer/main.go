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
	"github.com/telemetry/service/internal/csv"
	pb "github.com/telemetry/service/pkg/proto"
)

type Streamer struct {
	cfg       *config.Config
	client    pb.MessageQueueClient
	csvReader csv.Reader
	streamerID string
}

func NewStreamer(cfg *config.Config) (*Streamer, error) {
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

	// Initialize CSV reader
	csvReader, err := csv.NewCSVReader(cfg.CSVFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create CSV reader: %w", err)
	}

	return &Streamer{
		cfg:       cfg,
		client:    client,
		csvReader: csvReader,
		streamerID: cfg.ComponentID,
	}, nil
}

func (s *Streamer) Start(ctx context.Context) error {
	log.Printf("Streamer %s started with interval: %v", s.streamerID, s.cfg.ProcessInterval)

	ticker := time.NewTicker(s.cfg.ProcessInterval)
	defer ticker.Stop()

	// Process immediately on start, then follow the interval
	if err := s.processNext(ctx); err != nil {
		log.Printf("Error processing: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.processNext(ctx); err != nil {
				log.Printf("Error processing: %v", err)
			}
		}
	}
}

func (s *Streamer) processNext(ctx context.Context) error {
	// Get next row assignment from queue
	resp, err := s.client.GetNextRow(ctx, &pb.GetNextRowRequest{
		StreamerId: s.streamerID,
	})
	if err != nil {
		return fmt.Errorf("failed to get next row: %w", err)
	}

	if resp.Error != "" {
		return fmt.Errorf("queue error: %s", resp.Error)
	}

	if !resp.HasMore {
		log.Printf("No more rows available")
		return nil
	}

	// Read the assigned row from CSV
	data, err := s.csvReader.GetRow(resp.RowNumber)
	if err != nil {
		return fmt.Errorf("failed to read row %d: %w", resp.RowNumber, err)
	}

	// Generate unique ID and set processed time
	data.ID = fmt.Sprintf("%s-%d-%d", s.streamerID, resp.RowNumber, time.Now().UnixNano())
	data.ProcessedAt = time.Now()
	data.RowNumber = resp.RowNumber

	// Publish to queue
	pubResp, err := s.client.Publish(ctx, &pb.PublishRequest{
		Message: &pb.TelemetryMessage{
			Id:            data.ID,
			Datatimestamp: data.DataTimestamp,
			MetricName:    data.MetricName,
			GpuId:         data.GPUID,
			Device:        data.Device,
			Uuid:          data.UUID,
			ModelName:     data.ModelName,
			Hostname:      data.Hostname,
			Container:     data.Container,
			Pod:           data.Pod,
			Namespace:     data.Namespace,
			Value:         data.Value,
			LabelsRaw:     data.LabelsRaw,
			ProcessedAt:   data.ProcessedAt.UnixNano(),
		},
	})
	if err != nil {
		return fmt.Errorf("failed to publish: %w", err)
	}

	if !pubResp.Success {
		return fmt.Errorf("publish failed: %s", pubResp.Error)
	}

	log.Printf("[%s] Published row %d: GPU %s, UUID %s, Value %s",
		s.streamerID, resp.RowNumber, data.GPUID, data.UUID, data.Value)

	return nil
}

func (s *Streamer) Close() error {
	return s.csvReader.Close()
}

func main() {
	cfg := config.LoadConfig()

	log.Printf("Starting Telemetry Streamer...")
	log.Printf("Streamer ID: %s", cfg.ComponentID)
	log.Printf("Queue Address: %s", cfg.QueueAddr)
	log.Printf("Process Interval: %v", cfg.ProcessInterval)

	streamer, err := NewStreamer(cfg)
	if err != nil {
		log.Fatalf("Failed to create streamer: %v", err)
	}
	defer streamer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start streaming in goroutine
	go func() {
		if err := streamer.Start(ctx); err != nil {
			if err != context.Canceled {
				log.Printf("Streamer error: %v", err)
			}
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel()
	time.Sleep(1 * time.Second)
	log.Println("Streamer stopped")
}