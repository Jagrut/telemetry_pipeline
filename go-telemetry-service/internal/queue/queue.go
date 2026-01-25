package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/telemetry/service/internal/models"
)

// Message represents a queued message with metadata
type Message struct {
	ID           string
	Data         *models.TelemetryData
	PublishedAt  time.Time
	DeliveredAt  *time.Time
	ConsumerID   string
	RetryCount   int
	Acknowledged bool
}

// Queue interface defines the message queue operations
type Queue interface {
	Publish(ctx context.Context, data *models.TelemetryData) error
	Consume(ctx context.Context, consumerID string, batchSize int) ([]*Message, error)
	Acknowledge(ctx context.Context, consumerID string, messageIDs []string) error
	GetNextRow(ctx context.Context, streamerID string) (int64, bool, error)
	GetStats() QueueStats
	Start(ctx context.Context)
	Close() error
}

// QueueStats holds queue statistics
type QueueStats struct {
	QueueSize      int64
	PendingAcks    int64
	TotalRows      int64
	ProcessedRows  int64
	TotalPublished int64
	TotalConsumed  int64
	TotalAcked     int64
	TotalDropped   int64  // Messages dropped after max retries
}

// MemoryQueue implements Queue with in-memory storage
type MemoryQueue struct {
	mu             sync.RWMutex
	messages       map[string]*Message
	queue          []*Message
	ackTimeout     time.Duration
	maxRetries     int
	stats          QueueStats
	
	// Row assignment tracking
	rowMu          sync.RWMutex
	nextRow        int64
	assignedRows   map[string]int64 // streamerID -> rowNumber
	rowAssignments map[int64]string // rowNumber -> streamerID
	totalRows      int64
	
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
}

// NewMemoryQueue creates a new in-memory queue
func NewMemoryQueue(ackTimeout time.Duration, maxRetries int, totalRows int64) Queue {
	ctx, cancel := context.WithCancel(context.Background())
	return &MemoryQueue{
		messages:       make(map[string]*Message),
		queue:          make([]*Message, 0),
		ackTimeout:     ackTimeout,
		maxRetries:     maxRetries,
		assignedRows:   make(map[string]int64),
		rowAssignments: make(map[int64]string),
		nextRow:        0,
		totalRows:      totalRows,
		ctx:            ctx,
		cancel:         cancel,
		stats: QueueStats{
			TotalRows: totalRows,
		},
	}
}

// Start begins background processes for the queue
func (q *MemoryQueue) Start(ctx context.Context) {
	q.wg.Add(1)
	go q.runAckMonitor()
}

// runAckMonitor monitors for unacknowledged messages and reassigns them
func (q *MemoryQueue) runAckMonitor() {
	defer q.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-q.ctx.Done():
			return
		case <-ticker.C:
			q.checkUnacknowledgedMessages()
		}
	}
}

// checkUnacknowledgedMessages finds and reassigns timed-out messages
func (q *MemoryQueue) checkUnacknowledgedMessages() {
	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now()
	for _, msg := range q.messages {
		if msg.Acknowledged || msg.DeliveredAt == nil {
			continue
		}

		if now.Sub(*msg.DeliveredAt) > q.ackTimeout {
			if msg.RetryCount < q.maxRetries {
				// Reassign message - decrement pending acks and increment queue size
				msg.DeliveredAt = nil
				msg.ConsumerID = ""
				msg.RetryCount++
				q.queue = append(q.queue, msg)
				q.stats.QueueSize++      // Message is back in queue
				q.stats.PendingAcks--    // No longer pending
			} else {
				// Max retries exceeded, drop the message
				msg.Acknowledged = true
				q.stats.PendingAcks--    // No longer pending
				q.stats.TotalDropped++   // Track dropped messages
			}
		}
	}
}

// Publish adds a message to the queue
func (q *MemoryQueue) Publish(ctx context.Context, data *models.TelemetryData) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	msg := &Message{
		ID:          data.ID,
		Data:        data,
		PublishedAt: time.Now(),
	}

	q.messages[msg.ID] = msg
	q.queue = append(q.queue, msg)
	q.stats.QueueSize++
	q.stats.TotalPublished++

	return nil
}

// Consume retrieves messages from the queue
func (q *MemoryQueue) Consume(ctx context.Context, consumerID string, batchSize int) ([]*Message, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.queue) == 0 {
		return []*Message{}, nil
	}

	count := batchSize
	if count > len(q.queue) {
		count = len(q.queue)
	}

	result := make([]*Message, 0, count)
	now := time.Now()

	for i := 0; i < count; i++ {
		msg := q.queue[i]
		msg.DeliveredAt = &now
		msg.ConsumerID = consumerID
		result = append(result, msg)
	}

	q.queue = q.queue[count:]
	q.stats.QueueSize -= int64(count)
	q.stats.PendingAcks += int64(count)
	q.stats.TotalConsumed += int64(count)

	return result, nil
}

// Acknowledge marks messages as successfully processed
func (q *MemoryQueue) Acknowledge(ctx context.Context, consumerID string, messageIDs []string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for _, msgID := range messageIDs {
		if msg, exists := q.messages[msgID]; exists {
			if msg.ConsumerID == consumerID && !msg.Acknowledged {
				msg.Acknowledged = true
				q.stats.PendingAcks--
				q.stats.TotalAcked++
			}
		}
	}

	return nil
}

// GetNextRow assigns the next available CSV row to a streamer
func (q *MemoryQueue) GetNextRow(ctx context.Context, streamerID string) (int64, bool, error) {
	q.rowMu.Lock()
	defer q.rowMu.Unlock()

	// Check if this streamer already has an assignment that was completed
	if existingRow, exists := q.assignedRows[streamerID]; exists {
		// Remove old assignment
		delete(q.rowAssignments, existingRow)
		delete(q.assignedRows, streamerID)
		q.stats.ProcessedRows++
	}

	// Find next unassigned row
	for {
		if q.nextRow >= q.totalRows {
			// Wrap around for continuous streaming
			q.nextRow = 0
		}

		// Check if row is already assigned
		if _, assigned := q.rowAssignments[q.nextRow]; !assigned {
			rowNum := q.nextRow
			q.assignedRows[streamerID] = rowNum
			q.rowAssignments[rowNum] = streamerID
			q.nextRow++
			return rowNum, true, nil
		}

		q.nextRow++

		// Prevent infinite loop if all rows are assigned
		if len(q.rowAssignments) >= int(q.totalRows) {
			return -1, false, fmt.Errorf("all rows currently assigned")
		}
	}
}

// GetStats returns current queue statistics
func (q *MemoryQueue) GetStats() QueueStats {
	q.mu.RLock()
	defer q.mu.RUnlock()
	q.rowMu.RLock()
	defer q.rowMu.RUnlock()

	return q.stats
}

// Close shuts down the queue
func (q *MemoryQueue) Close() error {
	q.cancel()
	q.wg.Wait()
	return nil
}