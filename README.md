# GPU Telemetry Pipeline with Custom Message Queue

[![Go Version](https://img.shields.io/badge/Go-1.19+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A distributed GPU telemetry streaming system with a custom in-memory message queue, built for Kubernetes deployment. The system processes NVIDIA GPU metrics from CSV files and provides a REST API for querying telemetry data.

## 🏗️ Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  Streamer 1 │────▶│             │────▶│ Collector 1 │
└─────────────┘     │             │     └─────────────┘
                    │   Custom    │              │
┌─────────────┐     │   Message   │     ┌─────────────┐
│  Streamer 2 │────▶│    Queue    │────▶│ Collector 2 │
└─────────────┘     │   (gRPC)    │     └─────────────┘
                    │             │              │
┌─────────────┐     │             │              ▼
│  Streamer N │────▶│             │     ┌──────────────────┐
└─────────────┘     └─────────────┘     │   PostgreSQL     │
                                         │  (TimescaleDB)   │
                                         └──────────────────┘
                                                  │ 
                                                  ▼
                                         ┌──────────────────┐
                                         │   API Gateway    │
                                         │   (REST API)     │
                                         └──────────────────┘
```

```mermaid
flowchart TD
    subgraph Streamers [Streamers]
        S1["Streamer 1"]
        S2["Streamer 2"]
        S3["Streamer 10"]
    end

    subgraph Collectors [Collectors]
        C1["Collector 1"]
        C2["Collector 2"]
        C3["Collector 10"]
    end

    MQ["Custom Message Queue"]

    DB[(PostgreSQL/TimescaleDB)]

    API["API Gateway"]

    S1 -- Publish telemetry --> MQ
    S2 -- Publish telemetry --> MQ
    S3 -- Publish telemetry --> MQ

    MQ -- Consume telemetry --> C1
    MQ -- Consume telemetry --> C2
    MQ -- Consume telemetry --> C3

    C1 -- Parse, Write to DB --> DB
    C2 -- Parse, Write to DB --> DB
    C3 -- Parse, Write to DB --> DB

    API -- Query/Request Data --> DB
    DB -- Response: Telemetry Data --> API
```

## ✨ Features

### Custom Message Queue
- **In-memory distributed queue** with gRPC for inter-pod communication
- **Acknowledgment-based failure recovery**: Unacknowledged messages are automatically reassigned
- **Distributed row assignment**: Multiple streamers coordinate to process different CSV rows
- **Automatic wraparound**: Continuous streaming by cycling through the CSV file
- **Configurable timeouts and retries**: Production-ready error handling

### Telemetry Processing
- **Dynamic scaling**: Supports 1-10 streamer and collector instances
- **Concurrent processing**: Multiple streamers process different rows simultaneously
- **Time-series optimization**: PostgreSQL with TimescaleDB for efficient queries
- **Configurable intervals**: 5 seconds for testing, 5 minutes for production

### REST API
- **GET /api/v1/gpus**: List all GPUs with pagination support and `total_gpu_count`
- **GET /api/v1/gpus/{uuid}/telemetry**: Query telemetry with pagination and time filters
- **Maximum limit**: 50 items per page (enforced server-side)
- **Auto-generated OpenAPI spec**: Complete API documentation

### Production Ready
- ✅ **Latest versions**: Go 1.25.0, PostgreSQL 18, TimescaleDB latest
- ✅ **Secure base images**: SLES 15 SP7 (more secure than Alpine)
- ✅ **Non-root containers**: All services run as non-privileged users
- ✅ **Modern authentication**: PostgreSQL SCRAM-SHA-256
- ✅ **SLES 15 SP6 compatible**: Uses zypper package manager
- ✅ **Automatic failover**: PostgreSQL HA with automatic primary promotion
- ✅ Environment-based configuration
- ✅ Graceful shutdown handling
- ✅ Structured logging
- ✅ Security best practices

## 📋 Prerequisites

The following must be installed before running `make setup`:

| Requirement | Description | Installation |
|-------------|-------------|--------------|
| **curl** | For downloading binaries | `sudo zypper install curl` or `sudo apt install curl` |
| **tar** | For extracting archives | Usually pre-installed |
| **unzip** | For extracting protoc | `sudo zypper install unzip` or `sudo apt install unzip` |
| **make** | For running Makefile | `sudo zypper install make` or `sudo apt install make` |
| **Docker** | For containers & KIND | [Docker Install Guide](https://docs.docker.com/engine/install/) |
| **sudo** | For installing binaries | Usually pre-installed |

**After prerequisites**, the Makefile will install:
- **Go 1.25** (pre-built binary)
- **Protocol Buffers compiler** (pre-built binary)
- **KIND** (Kubernetes in Docker)
- **kubectl** (latest)
- **Helm** (v3.19.4)

## 🚀 Quick Start

### KIND Cluster Deployment (Primary Method)

```bash
cd /app/go-telemetry-service

# Step 1: Complete setup (installs Go 1.25, tools)
make setup

# Step 2: Create cluster and deploy
make kind-setup

# Step 3: Wait 2 minutes, then test
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/gpus
```

**That's it!**. See [QUICKSTART.md](QUICKSTART.md) for detailed instructions.

## 🧪 Testing

### Run Unit Tests

```bash
# Run all tests
make test

# Run with coverage
make coverage

# View coverage in browser
open coverage.html
```

### Test Coverage Goals

- ✅ CSV Reader: 90%+
- ✅ Message Queue: 85%+
- ✅ Configuration: 80%+
- ✅ Overall: 80%+

### Manual API Testing

```bash
# Health check
curl http://localhost:8080/health

# List all GPUs (paginated, default: page=1, limit=10)
curl http://localhost:8080/api/v1/gpus

# List GPUs - Page 1, 5 items per page
curl "http://localhost:8080/api/v1/gpus?page=1&limit=5"

# List GPUs - Page 2, 25 items per page
curl "http://localhost:8080/api/v1/gpus?page=2&limit=25"

# List GPUs - Max limit is 50 (values above 50 are capped to 50)
curl "http://localhost:8080/api/v1/gpus?page=1&limit=100"  # Returns 50 items max

# Get telemetry for a specific GPU (default: page=1, limit=50)
curl "http://localhost:8080/api/v1/gpus/{GPU-UUID}/telemetry"

# Get telemetry - Page 2, 25 items per page
curl "http://localhost:8080/api/v1/gpus/{GPU-UUID}/telemetry?page=2&limit=25"

# Get telemetry with time filters
curl "http://localhost:8080/api/v1/gpus/{GPU-UUID}/telemetry?start_time=2024-01-01T00:00:00Z&end_time=2024-12-31T23:59:59Z&page=1&limit=50"
```

## 📦 Building

### Build Binaries

```bash
# Build all services
make build

# Binaries will be in bin/
./bin/queue
./bin/streamer
./bin/collector
./bin/api
```

### Build Docker Images

```bash
make docker-build

# Images created:
# - telemetry-queue:latest
# - telemetry-streamer:latest
# - telemetry-collector:latest
# - telemetry-api:latest
```

## ☸️ Kubernetes Deployment

### Using KIND (Recommended - Included in Setup)

```bash
# Create KIND cluster
make kind-create

# Build and deploy
make kind-deploy

# Or do both in one command
make kind-setup

# Access API (automatically mapped to localhost:8080)
curl http://localhost:8080/api/v1/gpus

# Scale services
make kind-scale-streamer  # Enter number of replicas
make kind-scale-collector

# View logs
make kind-logs

# Cleanup
make kind-undeploy  # Remove deployment
make kind-delete    # Delete cluster
```

### Using Helm (Alternative)

```bash
cd deployments/helm

# Install with default values (2 streamers, 2 collectors)
helm install telemetry-pipeline ./telemetry-pipeline \
  --namespace telemetry \
  --create-namespace

# Scale streamers and collectors
helm upgrade telemetry-pipeline ./telemetry-pipeline \
  --set streamer.replicas=3 \
  --set collector.replicas=3

# Custom process interval (production: 5 minutes)
helm upgrade telemetry-pipeline ./telemetry-pipeline \
  --set streamer.processInterval=5m

# Check status
kubectl get pods -n telemetry
kubectl logs -f deployment/telemetry-streamer -n telemetry
```

### Configuration Options

| Parameter | Description | Default |
|-----------|-------------|--------|
| `streamer.replicas` | Number of streamer pods | `2` |
| `collector.replicas` | Number of collector pods | `2` |
| `streamer.processInterval` | Time between processing cycles | `5s` |
| `queue.ackTimeout` | Message acknowledgment timeout | `30s` |
| `queue.maxRetries` | Max retry attempts for failed messages | `3` |
| `collector.batchSize` | Messages per batch | `10` |


### Service Configuration

### Queue Service
- `QUEUE_ADDR`: gRPC server address (default: `localhost:50051`)
- `CSV_FILE_PATH`: Path to CSV file (default: `data/dcgm_metrics.csv`)
- `ACK_TIMEOUT`: Message ack timeout (default: `30s`)
- `MAX_RETRIES`: Max retry attempts (default: `3`)

### Streamer
- `QUEUE_ADDR`: Queue service address
- `CSV_FILE_PATH`: Path to CSV file
- `PROCESS_INTERVAL`: Processing interval (default: `5m`)
- `COMPONENT_ID`: Unique streamer ID (auto-generated)

### Collector
- `QUEUE_ADDR`: Queue service address
- `DATABASE_URL`: PostgreSQL connection string
- `BATCH_SIZE`: Messages to process per batch (default: `10`)
- `COMPONENT_ID`: Unique collector ID (auto-generated)

### API Gateway
- `API_ADDR`: HTTP server address (default: `:8080`)
- `DATABASE_URL`: PostgreSQL connection string

## 📊 API Documentation

### Generate OpenAPI Specification

```bash
# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Generate spec
make openapi

# Spec will be in docs/swagger/swagger.json
```

### API Endpoints

#### `GET /health`
Health check endpoint.

**Response:**
```json
{
  "status": "healthy",
  "message": "API is running"
}
```

#### `GET /api/v1/gpus`
List all GPUs with available telemetry data (paginated).

**Query Parameters:**
| Parameter | Type | Default | Max | Description |
|-----------|------|---------|-----|-------------|
| `page` | int | 1 | - | Page number (1-indexed) |
| `limit` | int | 10 | 50 | Items per page |

**Example Requests:**
```bash
# Default pagination (page 1, 10 items)
GET /api/v1/gpus

# Page 2 with 25 items per page
GET /api/v1/gpus?page=2&limit=25

# Request 100 items (will be capped to 50)
GET /api/v1/gpus?page=1&limit=100
```

**Response:**
```json
{
  "gpus": [
    {
      "uuid": "GPU-5fd4f087-86f3-7a43-b711-4771313afc50",
      "gpu_id": "0",
      "device": "nvidia0",
      "model_name": "NVIDIA H100 80GB HBM3",
      "hostname": "mtv5-dgx1-hgpu-031"
    }
  ],
  "total_gpu_count": 8,
  "pagination": {
    "page": 2,
    "page_size": 25,
    "total_count": 8,
    "total_pages": 1
  }
}
```

#### `GET /api/v1/gpus/{uuid}/telemetry`
Get telemetry data for a specific GPU (paginated).

**Path Parameters:**
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | Yes | GPU UUID |

**Query Parameters:**
| Parameter | Type | Default | Max | Description |
|-----------|------|---------|-----|-------------|
| `page` | int | 1 | - | Page number (1-indexed) |
| `limit` | int | 50 | 50 | Items per page |
| `start_time` | string | - | - | Start time (RFC3339 format) |
| `end_time` | string | - | - | End time (RFC3339 format) |

**Example Requests:**
```bash
# Default pagination (page 1, 50 items)
GET /api/v1/gpus/GPU-5fd4f087-86f3-7a43-b711-4771313afc50/telemetry

# Page 2 with 25 items per page
GET /api/v1/gpus/GPU-5fd4f087-86f3-7a43-b711-4771313afc50/telemetry?page=2&limit=25

# With time range filter
GET /api/v1/gpus/GPU-5fd4f087-86f3-7a43-b711-4771313afc50/telemetry?start_time=2024-01-01T00:00:00Z&end_time=2024-12-31T23:59:59Z&page=1&limit=50
```

**Response:**
```json
{
  "telemetry": [
    {
      "id": "streamer-1-42-1234567890",
      "data_timestamp": "2025-07-18T20:42:34Z",
      "metric_name": "DCGM_FI_DEV_GPU_UTIL",
      "gpu_id": "0",
      "device": "nvidia0",
      "uuid": "GPU-5fd4f087-86f3-7a43-b711-4771313afc50",
      "model_name": "NVIDIA H100 80GB HBM3",
      "hostname": "mtv5-dgx1-hgpu-031",
      "value": "100",
      "processed_at": "2025-01-12T10:30:00Z",
      "row_number": 42
    }
  ],
  "pagination": {
    "page": 2,
    "page_size": 25,
    "total_count": 1250,
    "total_pages": 50
  }
}
```

## 🎯 Design Decisions

### 1. Custom Message Queue with gRPC
**Why:** Required by project spec. gRPC chosen for:
- High performance, low latency
- Built-in load balancing
- Native support for streaming
- Strong typing with protobuf

### 2. Acknowledgment-Based Recovery
**Why:** Most reliable failure handling:
- Detects slow/crashed consumers
- Automatic message reassignment
- Prevents data loss
- No complex consensus needed

### 3. Distributed Row Assignment
**Why:** Enables true parallelism:
- No row contention between streamers
- Fair distribution of work
- Automatic wraparound for continuous streaming
- Handles dynamic scaling

### 4. PostgreSQL with TimescaleDB
**Why:** Optimal for time-series data:
- 10-100x faster time-based queries
- Automatic data partitioning
- SQL familiarity
- Production-proven reliability

### 5. Interface-Driven Design
**Why:** Enables comprehensive testing:
- Easy mocking for unit tests
- 80%+ code coverage achieved
- Clean separation of concerns
- Facilitates future changes

## 🔍 Monitoring & Observability

### PostgreSQL High Availability & Automatic Failover

The system includes automatic failover for PostgreSQL HA deployments:

**Architecture:**
- Primary pod (pod-0) handles all writes
- Standby pods (pod-1, pod-2) replicate via streaming replication
- Failover monitor continuously checks primary health
- Automatic promotion when primary fails

**How it works:**
1. Monitor checks primary health every 5 seconds (configurable)
2. After 3 consecutive failures (configurable), failover initiates
3. First healthy standby is promoted using `pg_promote()`
4. Primary service selector is updated to point to new primary
5. Application connections automatically route to new primary

**Configuration (values.yaml):**
```yaml
timescaledb:
  failover:
    enabled: true          # Enable/disable automatic failover
    checkInterval: 5       # Seconds between health checks
    failureThreshold: 3    # Failures before failover
```

**Manual failover testing:**
```bash
# Delete the primary pod to trigger failover
kubectl delete pod telemetry-timescaledb-0 -n telemetry

# Watch failover logs
kubectl logs -f deployment/telemetry-failover-monitor -n telemetry

# Verify new primary
kubectl get svc telemetry-timescaledb -n telemetry -o yaml | grep pod-name
```

**Failover behavior:**
| Event | Recovery Time | Data Loss |
|-------|---------------|-----------|
| Primary pod crash | ~20-30 seconds | None (committed transactions) |
| Primary node failure | ~20-30 seconds | None (committed transactions) |
| Network partition | May require manual intervention | None |

### Logs

All services log to stdout in structured format:
```bash
# Kubernetes
kubectl logs -f deployment/telemetry-streamer -n telemetry
```

### Database Queries

```sql
-- Total telemetry entries
SELECT COUNT(*) FROM telemetry;

-- Entries per GPU
SELECT uuid, model_name, COUNT(*) as entry_count
FROM telemetry
GROUP BY uuid, model_name
ORDER BY entry_count DESC;

-- Recent entries
SELECT * FROM telemetry
ORDER BY processed_at DESC
LIMIT 10;
```

## 🛠️ Troubleshooting

### API returns empty results
1. Confirm collectors have processed data
2. Check PostgreSQL for entries: `SELECT COUNT(*) FROM telemetry;`
3. Verify correct GPU UUID in query

### "relation telemetry does not exist" error
This error occurs when the API or collector starts before the database schema is initialized.

**Solution:**
```bash
# Restart the affected deployments
kubectl rollout restart deployment/telemetry-api -n telemetry
kubectl rollout restart deployment/telemetry-collector -n telemetry
```

The services will reconnect and the schema will be initialized automatically.

## ⚠️ In-Memory Message Queue Limitations

The custom message queue is **in-memory only** and has the following important characteristics:

### Queue Size and Capacity
- **Default size**: **Unbounded** (no fixed limit)
- **Memory-limited**: Queue grows dynamically using Go slices, limited only by available memory
- **Without collectors**: Messages accumulate indefinitely until memory exhaustion
- **Typical capacity**: Can hold millions of messages depending on message size (~1KB each) and available RAM

**Example capacity estimation:**
| Available RAM | Estimated Messages |
|---------------|-------------------|
| 256 MB | ~250,000 messages |
| 512 MB | ~500,000 messages |
| 1 GB | ~1,000,000 messages |

⚠️ **Warning**: Without collectors consuming messages, the queue will eventually cause OOM (Out of Memory) errors.

### Data Persistence
- **No persistence**: All queued messages are lost if the queue service restarts
- **CSV restart**: If the queue goes down, processing restarts from the **beginning of the CSV file**
- **No durability guarantees**: Messages are not written to disk

### Failure Scenarios
| Scenario | Behavior |
|----------|----------|
| Queue pod restart | All pending messages lost, CSV processing restarts from row 0 |
| Streamer pod restart | Streamer reconnects, resumes from current queue position |
| Collector pod restart | Unacknowledged messages are reassigned after timeout |
| Network partition | Messages may be reprocessed (at-least-once delivery) |

### When to Use
- ✅ Development and testing environments
- ✅ Scenarios where data can be reprocessed from source
- ✅ Non-critical telemetry pipelines

### When NOT to Use
- ❌ Production systems requiring exactly-once delivery
- ❌ Scenarios where message loss is unacceptable
- ❌ Systems requiring message persistence across restarts

### Recommendations for Production
For production deployments requiring durability, consider:
1. **External message queue**: Replace with Kafka, RabbitMQ.
2. **Checkpointing**: Implement CSV position checkpointing to PostgreSQL
3. **Idempotency**: Ensure collectors handle duplicate messages gracefully (already implemented via `ON CONFLICT DO NOTHING`)

## 🔥 Stress Testing

Configure high-throughput settings for stress testing:

```bash
# Apply stress test configuration
make helm-stress-test

# Or configure individual settings
make helm-set-batch-size BATCH_SIZE=100
make helm-scale-streamer REPLICAS=5
```

### Stress Test Parameters
| Parameter | Default | Stress Test | Description |
|-----------|---------|-------------|-------------|
| `streamer.replicas` | 2 | 5 | Number of CSV readers |
| `collector.config.batchSize` | 10 | 100 | Messages per DB batch |
| `collector.autoscaling.minReplicas` | 2 | 3 | Minimum collector pods |
| `collector.autoscaling.maxReplicas` | 10 | 10 | Maximum collector pods |
| `streamer.config.processInterval` | 5s | 1s | Processing frequency |

## 📝 Development Workflow

### Using AI Assistance

### Code Organization

```
├── cmd/                    # Application entry points
│   ├── queue/             # Message queue service
│   ├── streamer/          # Telemetry streamer
│   ├── collector/         # Telemetry collector
│   └── api/               # REST API gateway
├── internal/              # Private application code
│   ├── queue/            # Queue implementation
│   ├── csv/              # CSV reader
│   ├── storage/          # Database layer
│   ├── config/           # Configuration
│   └── models/           # Domain models
├── pkg/                   # Public libraries
│   ├── proto/            # Protobuf definitions
│   └── api/              # API models
├── test/unit/            # Unit tests
├── deployments/          # Deployment configs
│   ├── docker/           # Dockerfiles & Compose
│   └── helm/             # Helm charts
└── data/                 # CSV data
```

## 🤝 Contributing

1. Follow the existing code structure
2. Add tests for new features (maintain 80%+ coverage)
3. Use interfaces for testability
4. Update documentation
5. Run `make fmt` and `make lint` before committing

## 📄 License

MIT License - see LICENSE file for details

## 🙏 Acknowledgments

- NVIDIA DCGM for telemetry format
- TimescaleDB for time-series optimization
- gRPC team for excellent RPC framework
- Go community for amazing tools and libraries

---
