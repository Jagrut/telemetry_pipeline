package main

import (
	"context"
	//"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	"github.com/telemetry/service/internal/config"
	"github.com/telemetry/service/internal/csv"
	"github.com/telemetry/service/internal/models"
	"github.com/telemetry/service/internal/queue"
	pb "github.com/telemetry/service/pkg/proto"
)

type queueServer struct {
	pb.UnimplementedMessageQueueServer
	queue      queue.Queue
	csvReader  csv.Reader
}

func newQueueServer(q queue.Queue, reader csv.Reader) *queueServer {
	return &queueServer{
		queue:     q,
		csvReader: reader,
	}
}

func (s *queueServer) Publish(ctx context.Context, req *pb.PublishRequest) (*pb.PublishResponse, error) {
	if req.Message == nil {
		return &pb.PublishResponse{
			Success: false,
			Error:   "message is nil",
		}, nil
	}

	data := &models.TelemetryData{
		ID:            req.Message.Id,
		DataTimestamp: req.Message.Datatimestamp,
		MetricName:    req.Message.MetricName,
		GPUID:         req.Message.GpuId,
		Device:        req.Message.Device,
		UUID:          req.Message.Uuid,
		ModelName:     req.Message.ModelName,
		Hostname:      req.Message.Hostname,
		Container:     req.Message.Container,
		Pod:           req.Message.Pod,
		Namespace:     req.Message.Namespace,
		Value:         req.Message.Value,
		LabelsRaw:     req.Message.LabelsRaw,
		ProcessedAt:   time.Unix(0, req.Message.ProcessedAt),
	}

	if err := s.queue.Publish(ctx, data); err != nil {
		return &pb.PublishResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &pb.PublishResponse{Success: true}, nil
}

func (s *queueServer) Consume(ctx context.Context, req *pb.ConsumeRequest) (*pb.ConsumeResponse, error) {
	if req.ConsumerId == "" {
		return nil, status.Error(codes.InvalidArgument, "consumer_id is required")
	}

	batchSize := int(req.BatchSize)
	if batchSize <= 0 {
		batchSize = 1
	}

	messages, err := s.queue.Consume(ctx, req.ConsumerId, batchSize)
	if err != nil {
		return &pb.ConsumeResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	pbMessages := make([]*pb.TelemetryMessage, 0, len(messages))
	for _, msg := range messages {
		pbMessages = append(pbMessages, &pb.TelemetryMessage{
			Id:            msg.Data.ID,
			Datatimestamp: msg.Data.DataTimestamp,
			MetricName:    msg.Data.MetricName,
			GpuId:         msg.Data.GPUID,
			Device:        msg.Data.Device,
			Uuid:          msg.Data.UUID,
			ModelName:     msg.Data.ModelName,
			Hostname:      msg.Data.Hostname,
			Container:     msg.Data.Container,
			Pod:           msg.Data.Pod,
			Namespace:     msg.Data.Namespace,
			Value:         msg.Data.Value,
			LabelsRaw:     msg.Data.LabelsRaw,
			ProcessedAt:   msg.Data.ProcessedAt.UnixNano(),
		})
	}

	return &pb.ConsumeResponse{
		Messages: pbMessages,
		Success:  true,
	}, nil
}

func (s *queueServer) Acknowledge(ctx context.Context, req *pb.AckRequest) (*pb.AckResponse, error) {
	if req.ConsumerId == "" {
		return nil, status.Error(codes.InvalidArgument, "consumer_id is required")
	}

	if err := s.queue.Acknowledge(ctx, req.ConsumerId, req.MessageIds); err != nil {
		return &pb.AckResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &pb.AckResponse{Success: true}, nil
}

func (s *queueServer) GetNextRow(ctx context.Context, req *pb.GetNextRowRequest) (*pb.GetNextRowResponse, error) {
	if req.StreamerId == "" {
		return nil, status.Error(codes.InvalidArgument, "streamer_id is required")
	}

	rowNum, hasMore, err := s.queue.GetNextRow(ctx, req.StreamerId)
	if err != nil {
		return &pb.GetNextRowResponse{
			RowNumber: -1,
			HasMore:   false,
			Error:     err.Error(),
		}, nil
	}

	return &pb.GetNextRowResponse{
		RowNumber: rowNum,
		HasMore:   hasMore,
	}, nil
}

func (s *queueServer) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	stats := s.queue.GetStats()
	return &pb.HealthResponse{
		Healthy:       true,
		QueueSize:     stats.QueueSize,
		PendingAcks:   stats.PendingAcks,
		TotalRows:     stats.TotalRows,
		ProcessedRows: stats.ProcessedRows,
		TotalDropped:  stats.TotalDropped,
	}, nil
}

func main() {
	cfg := config.LoadConfig()

	log.Printf("Starting Message Queue Service...")
	log.Printf("Queue Address: %s", cfg.QueueAddr)
	log.Printf("CSV File: %s", cfg.CSVFilePath)

	// Initialize CSV reader
	csvReader, err := csv.NewCSVReader(cfg.CSVFilePath)
	if err != nil {
		log.Fatalf("Failed to create CSV reader: %v", err)
	}
	defer csvReader.Close()

	totalRows := csvReader.GetTotalRows()
	log.Printf("Total rows in CSV: %d", totalRows)

	// Create queue
	mq := queue.NewMemoryQueue(cfg.AckTimeout, cfg.MaxRetries, totalRows)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start queue background processes
	mq.Start(ctx)
	defer mq.Close()

	// Create gRPC server
	lis, err := net.Listen("tcp", cfg.QueueAddr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(10 * 1024 * 1024), // 10MB
		grpc.MaxSendMsgSize(10 * 1024 * 1024), // 10MB
	)

	queueSrv := newQueueServer(mq, csvReader)
	pb.RegisterMessageQueueServer(grpcServer, queueSrv)

	// Enable gRPC reflection for debugging with grpcurl
	reflection.Register(grpcServer)

	// Start server in goroutine
	go func() {
		log.Printf("Queue server listening on %s", cfg.QueueAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	grpcServer.GracefulStop()
	log.Println("Server stopped")
}