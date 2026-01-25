package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/telemetry/service/internal/config"
	"github.com/telemetry/service/internal/models"
	"github.com/telemetry/service/internal/storage"
	api "github.com/telemetry/service/pkg/api"
)

// @title GPU Telemetry API
// @version 1.0
// @description API for accessing GPU telemetry data
// @host localhost:8080
// @BasePath /api/v1
type APIServer struct {
	storage storage.Storage
	router  *gin.Engine
}

func NewAPIServer(store storage.Storage) *APIServer {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	api := &APIServer{
		storage: store,
		router:  router,
	}

	api.setupRoutes()
	return api
}

func (s *APIServer) setupRoutes() {
	// Health check
	s.router.GET("/health", s.healthHandler)

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/gpus", s.listGPUsHandler)
		v1.GET("/gpus/:uuid/telemetry", s.getTelemetryHandler)
	}
}

// @Summary Health check
// @Description Check if the API is healthy
// @Tags health
// @Produce json
// @Success 200 {object} api.HealthResponse
// @Router /health [get]
func (s *APIServer) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, api.HealthResponse{
		Status:  "healthy",
		Message: "API is running",
	})
}

// @Summary List all GPUs
// @Description Get a paginated list of all GPUs for which telemetry data is available
// @Tags gpus
// @Produce json
// @Param page query int false "Page number (1-indexed)" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Success 200 {object} api.GPUListResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /api/v1/gpus [get]
func (s *APIServer) listGPUsHandler(c *gin.Context) {
	ctx := context.Background()

	// Parse pagination parameters
	page := 1
	limit := 10
	const maxLimit = 50

	if pageStr := c.Query("page"); pageStr != "" {
		var pageInt int
		if _, err := fmt.Sscanf(pageStr, "%d", &pageInt); err == nil && pageInt > 0 {
			page = pageInt
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		var limitInt int
		if _, err := fmt.Sscanf(limitStr, "%d", &limitInt); err == nil && limitInt > 0 {
			limit = limitInt
		}
	}

	// Enforce maximum limit
	if limit > maxLimit {
		limit = maxLimit
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get total count first
	totalCount, err := s.storage.GetTotalGPUCount(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed to count GPUs",
			Message: err.Error(),
		})
		return
	}

	// Get paginated GPUs
	gpus, err := s.storage.GetAllGPUsPaginated(ctx, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed to retrieve GPUs",
			Message: err.Error(),
		})
		return
	}

	// Build response
	gpuResponses := make([]api.GPUResponse, 0, len(gpus))
	for _, gpu := range gpus {
		gpuResponses = append(gpuResponses, api.GPUResponse{
			UUID:      gpu.UUID,
			GPUID:     gpu.GPUID,
			Device:    gpu.Device,
			ModelName: gpu.ModelName,
			Hostname:  gpu.Hostname,
		})
	}

	// Calculate total pages
	totalPages := totalCount / limit
	if totalCount%limit > 0 {
		totalPages++
	}

	response := api.GPUListResponse{
		GPUs:          gpuResponses,
		TotalGPUCount: totalCount,
		Pagination: api.PaginationMetadata{
			Page:       page,
			PageSize:   limit,
			TotalCount: totalCount,
			TotalPages: totalPages,
		},
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get telemetry for a GPU
// @Description Get paginated telemetry entries for a specific GPU, ordered by time
// @Tags telemetry
// @Produce json
// @Param uuid path string true "GPU UUID"
// @Param start_time query string false "Start time (RFC3339 format)"
// @Param end_time query string false "End time (RFC3339 format)"
// @Param page query int false "Page number (1-indexed)" default(1)
// @Param limit query int false "Number of items per page (max: 50)" default(50)
// @Success 200 {object} api.TelemetryListResponse
// @Failure 400 {object} api.ErrorResponse
// @Failure 500 {object} api.ErrorResponse
// @Router /api/v1/gpus/{uuid}/telemetry [get]
func (s *APIServer) getTelemetryHandler(c *gin.Context) {
	ctx := context.Background()
	uuid := c.Param("uuid")

	if uuid == "" {
		c.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error:   "uuid is required",
			Message: "GPU UUID must be provided",
		})
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 50
	const maxLimit = 50

	if pageStr := c.Query("page"); pageStr != "" {
		var pageInt int
		if _, err := fmt.Sscanf(pageStr, "%d", &pageInt); err == nil && pageInt > 0 {
			page = pageInt
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		var limitInt int
		if _, err := fmt.Sscanf(limitStr, "%d", &limitInt); err == nil && limitInt > 0 {
			limit = limitInt
		}
	}

	// Enforce maximum limit
	if limit > maxLimit {
		limit = maxLimit
	}

	// Calculate offset
	offset := (page - 1) * limit

	query := models.TelemetryQuery{
		GPUUUID: uuid,
		Limit:   limit,
		Offset:  offset,
	}

	// Parse time filters
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			query.StartTime = &startTime
		}
	}

	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			query.EndTime = &endTime
		}
	}

	// Validate start_time < end_time if both provided
	if query.StartTime != nil && query.EndTime != nil {
		if query.StartTime.After(*query.EndTime) {
			c.JSON(http.StatusBadRequest, api.ErrorResponse{
				Error:   "invalid_time_range",
				Message: "start_time must be before end_time",
			})
			return
		}
	}

	// Get total count for this GPU
	totalCount, err := s.storage.GetTelemetryCount(ctx, uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed to count telemetry",
			Message: err.Error(),
		})
		return
	}

	// Get telemetry data
	telemetry, err := s.storage.GetTelemetryByGPU(ctx, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed to retrieve telemetry",
			Message: err.Error(),
		})
		return
	}

	// Build response
	telemetryResponses := make([]api.TelemetryResponse, 0, len(telemetry))
	for _, t := range telemetry {
		telemetryResponses = append(telemetryResponses, api.TelemetryResponse{
			ID:            t.ID,
			DataTimestamp: t.DataTimestamp,
			MetricName:    t.MetricName,
			GPUID:         t.GPUID,
			Device:        t.Device,
			UUID:          t.UUID,
			ModelName:     t.ModelName,
			Hostname:      t.Hostname,
			Container:     t.Container,
			Pod:           t.Pod,
			Namespace:     t.Namespace,
			Value:         t.Value,
			LabelsRaw:     t.LabelsRaw,
			ProcessedAt:   t.ProcessedAt,
			RowNumber:     t.RowNumber,
		})
	}

	// Calculate total pages
	totalPages := totalCount / limit
	if totalCount%limit > 0 {
		totalPages++
	}

	response := api.TelemetryListResponse{
		Telemetry: telemetryResponses,
		Pagination: api.PaginationMetadata{
			Page:       page,
			PageSize:   limit,
			TotalCount: totalCount,
			TotalPages: totalPages,
		},
	}

	c.JSON(http.StatusOK, response)
}

func (s *APIServer) Start(addr string) error {
	return s.router.Run(addr)
}

func main() {
	cfg := config.LoadConfig()

	log.Printf("Starting API Gateway...")
	log.Printf("API Address: %s", cfg.APIAddr)
	log.Printf("Database: %s", cfg.DatabaseURL)

	// Initialize storage
	store, err := storage.NewPostgresStorage(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to create storage: %v", err)
	}
	defer store.Close()

	// Initialize database schema
	if err := store.Initialize(context.Background()); err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Create API server
	apiServer := NewAPIServer(store)

	// Start server in goroutine
	go func() {
		log.Printf("API server listening on %s", cfg.APIAddr)
		if err := apiServer.Start(cfg.APIAddr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start API server: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	time.Sleep(1 * time.Second)
	log.Println("API server stopped")
}