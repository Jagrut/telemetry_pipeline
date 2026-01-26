# GPU Telemetry Pipeline with Custom Message Queue

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A distributed GPU telemetry streaming system with a custom in-memory message queue, built for Kubernetes deployment. The system processes NVIDIA GPU metrics from CSV files and provides a REST API for querying telemetry data.

## 🏗️ Architecture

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

## Host Machine Recommendations

Ensure your host has enough resources allocated to Docker. Multi-node clusters can consume 3–6 GB RAM and moderate CPU when idle; more under load.

| Component     | Recommended                    | Notes                                                                 |
|---------------|--------------------------------|-----------------------------------------------------------------------|
| **CPU**       | 8 cores                      |  Control-plane demands more for etcd and API server. |
| **RAM**       | 16 GB       |  16 GB+ avoids OOM and swapping. |
| **Disk**      | 50+ GB free                    | SSD recommended for speed.  |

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
- **Configurable intervals**: 5 seconds for testing, 5 minutes for production Recommended.

### REST API
- **GET /api/v1/gpus**: List all GPUs with pagination support and `total_gpu_count`
- **GET /api/v1/gpus/{uuid}/telemetry**: Query telemetry with pagination and time filters
- **Maximum limit**: 50 items per page (enforced server-side)
- **Auto-generated OpenAPI spec**: Complete API documentation

### Production Ready
- ✅ **Latest versions**: Go 1.25, PostgreSQL 17, TimescaleDB 2.21.2
- ✅ **Non-root containers**: All services run as non-privileged users
- ✅ **Modern authentication**: PostgreSQL SCRAM-SHA-256
- ✅ **Automatic failover**: PostgreSQL HA with automatic primary promotion
- ✅ Environment-based configuration
- ✅ Graceful shutdown handling
- ✅ Structured logging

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
- **Protocol Buffers compiler** (pre-built binary version:- 33.3)
- **KIND** (Kubernetes in Docker version:- v0.24.0)
- **kubectl** (v1.35.0)
- **Helm** (v3.19.4)

## 🚀 Quick Start

### KIND Cluster Deployment (Primary Method)

```bash
cd <Repo_Folder>/go-telemetry-service

# Step 1: Complete setup (installs Go 1.25, tools)
make setup

# Step 2: Create cluster and deploy
make kind-setup

# Step 3: Wait 2 minutes, then test
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/gpus
```

**That's it!**. See [QUICKSTART.md](QUICKSTART.md) for detailed instructions.

## 📖 Sample Installation Workflow

This section provides a complete, step-by-step installation guide for setting up the GPU Telemetry Pipeline from scratch.

### Step 1: Install Prerequisites

Before running the Makefile, ensure the following tools are installed on your system:

```bash
# On Ubuntu/Debian
sudo apt update
sudo apt install -y curl tar unzip make

# On SLES/openSUSE
sudo zypper install -y curl tar unzip make

# Install Docker (required for KIND)
# Follow: https://docs.docker.com/engine/install/

# Verify Docker is running
docker --version
docker ps
```

### Step 2: Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd go-telemetry-service

# Run complete setup (installs Go, protoc, KIND, kubectl, Helm)
make setup

# Verify installations
go version          # Should show Go 1.25.x
protoc --version    # Should show libprotoc 33.x
kind version        # Should show v0.24.0+

kubectl version --client # Should show v1.35.0+

helm version        # Should show v3.19.4+

```

### Step 3: Create Kubernetes Cluster

```bash
# Create KIND cluster with 1 control-plane + 3 worker nodes
make kind-create

# Verify cluster is running
kubectl get nodes
# Expected output:
# NAME                             STATUS   ROLES           AGE   VERSION
# telemetry-cluster-control-plane  Ready    control-plane   1m    v1.31.x
# telemetry-cluster-worker         Ready    <none>          1m    v1.31.x
# telemetry-cluster-worker2        Ready    <none>          1m    v1.31.x
# telemetry-cluster-worker3        Ready    <none>          1m    v1.31.x
```

### Step 4: Build and Deploy

```bash
# Build Docker images and deploy to KIND
make helm-deploy

# This will:
# 1. Build all service images (queue, streamer, collector, api)
# 2. Load images into KIND cluster
# 3. Deploy Helm chart with Patroni HA PostgreSQL
# 4. Wait for all pods to be ready
```

### Step 5: Verify Deployment

```bash
# Check all pods are running
kubectl get pods -n telemetry
# Expected: All pods should show "Running" status

# Check Patroni cluster health
make patroni-status
# Expected: 1 primary (master) + 2 replicas

# Check deployments
make deployment-status

# Full cluster health check
make cluster-health
```

### Step 6: Test the API

```bash
# Health check
curl http://localhost:8080/health
# Expected: {"status":"healthy","message":"API is running"}

# List GPUs (may be empty initially)
curl http://localhost:8080/api/v1/gpus

# Wait 1-2 minutes for data to be ingested, then try again
sleep 120
curl http://localhost:8080/api/v1/gpus
# Expected: JSON with GPU data and pagination
```

# To see available commands
make help

---



## 🔄 User Flow



This section describes typical user workflows for interacting with the telemetry pipeline.



### Flow 1: Querying GPU Telemetry Data



```
┌──────────┐     ┌─────────────┐     ┌─────────────────┐     ┌────────────┐
│  User    │────▶│  REST API   │────▶│   PostgreSQL    │────▶│  Response  │
│ (curl)   │     │  Gateway    │     │  (TimescaleDB)  │     │   (JSON)   │
└──────────┘     └─────────────┘     └─────────────────┘     └────────────┘
```

**Step-by-step:**

```bash
# 1. Check API health
curl http://localhost:8080/health

# 2. Get list of all GPUs (paginated)
curl "http://localhost:8080/api/v1/gpus?page=1&limit=10"

# 3. Extract a GPU UUID from the response
GPU_UUID="GPU-5fd4f087-86f3-7a43-b711-4771313afc50"

# 4. Query telemetry for that GPU
curl "http://localhost:8080/api/v1/gpus/${GPU_UUID}/telemetry?page=1&limit=25"

# 5. Filter by time range
curl "http://localhost:8080/api/v1/gpus/${GPU_UUID}/telemetry?start_time=2024-01-01T00:00:00Z&end_time=2024-12-31T23:59:59Z"
```

### Flow 2: Data Ingestion Pipeline

```
┌───────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────────────┐
│  CSV File │────▶│  Streamers  │────▶│   Message   │────▶│   Collectors    │
│           │     │  (1-10)     │     │    Queue    │     │    (1-10)       │
└───────────┘     └─────────────┘     └─────────────┘     └────────┬────────┘
                                                                    │
                                                                    ▼
                                                          ┌─────────────────┐
                                                          │   PostgreSQL    │
                                                          │  (TimescaleDB)  │
                                                          └─────────────────┘
```

**What happens internally:**

1. **Streamers** read CSV rows and publish to the message queue
2. **Queue** manages message delivery with acknowledgments
3. **Collectors** consume messages, parse data, batch-insert to database
4. **Database** stores telemetry in TimescaleDB hypertables

**Monitor the pipeline:**

```bash
# Watch pods in real-time
kubectl get pods -n telemetry -w

# View streamer logs
kubectl logs -f deployment/telemetry-streamer -n telemetry

# View collector logs
kubectl logs -f deployment/telemetry-collector -n telemetry

# Check queue health via gRPC
grpcurl -plaintext localhost:50051 queue.MessageQueue/Health
```

### Flow 3: Scaling the Pipeline

```bash
# Scale streamers to process CSV faster
make helm-scale-streamer REPLICAS=5

# Scale collectors to insert data faster
make collector-force-replicas REPLICAS=8

# Monitor scaling
kubectl get pods -n telemetry -w
kubectl get hpa -n telemetry
```

### Flow 4: High Availability Operations

```bash
# Check current Patroni cluster state
make patroni-status

# Perform planned failover (zero-downtime)
make patroni-switchover

# Simulate primary failure (for testing)
make test-failover

# After failover, verify data integrity
curl http://localhost:8080/api/v1/gpus
```

### Flow 5: Development Workflow

```bash
# 1. Make code changes
vim cmd/api/main.go

# 2. Run unit tests
make test

# 3. Run tests with coverage
make coverage
open coverage.html

# 4. Build binaries locally
make build

# 5. Rebuild and redeploy to KIND
make kind-load-images
kubectl rollout restart deployment -n telemetry

# 6. Generate updated OpenAPI docs
make openapi

# 7. Run system tests against deployed cluster
make test-system
```

### Flow 6: Cleanup and Reset

```bash
# Remove deployment but keep cluster
make helm-undeploy

# Redeploy fresh
make helm-deploy

# Complete cleanup (delete cluster)
make kind-delete

# Clean build artifacts
make clean

# Deep clean (remove cluster + prune Docker)
make clean-all
```

---

## 🧪 Testing

### Run Unit Tests

```bash
# Run all unit tests
make test

# Run with coverage
make coverage

# View coverage in browser
open coverage.html
```

### Run System & E2E Tests

System tests require a running KIND cluster with the telemetry-pipeline deployed.

```bash
# Run all system tests (requires deployed cluster)
make test-system

# Run all tests (unit + system)
make test-all

# Run failover test (simulates primary failure - destructive!)
make test-failover
```

### E2E Integration Tests

The system test suite includes comprehensive end-to-end tests:

| Test | Description |
|------|-------------|
| `TestE2EDataIngestionPipeline` | Tests complete CSV → Queue → Collector → DB → API flow |
| `TestE2EAPIEndpointCoverage` | Comprehensive API endpoint testing with pagination |
| `TestE2EServiceResilience` | Tests service restart and recovery |
| `TestE2EQueueMessageFlow` | Validates message flow through queue |
| `TestE2EDatabaseIntegrity` | Verifies database data integrity and hypertables |

### Test Coverage Goals

- ✅ CSV Reader: 93%+
- ✅ Message Queue: 97%+
- ✅ Configuration: 100%
- ✅ **Overall: 97%**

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
- `PROCESS_INTERVAL`: Processing interval (default: `5s`)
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

## 🎯 Design Decisions

### 1. Gin Web Framework for REST API
**Why Gin over alternatives (net/http, Echo, Fiber):**
- **Performance**: One of the fastest Go HTTP frameworks with minimal allocations
- **Middleware ecosystem**: Built-in logging, recovery, CORS support out of the box
- **Route grouping**: Clean API versioning with `router.Group("/api/v1")`
- **JSON binding**: Automatic request/response JSON marshaling with validation
- **Production-proven**: Used by major companies, extensive documentation

### 2. Custom Message Queue with gRPC
**Why custom queue over Kafka/RabbitMQ/NATS:**
- **Project requirement**: Spec mandated custom implementation
- **Simplicity**: No external dependencies to manage
- **gRPC benefits**: High performance, low latency, native streaming, strong typing with protobuf
- **Learning opportunity**: Demonstrates queue internals (ack handling, retries, consumer groups)

### 3. Acknowledgment-Based Recovery with 3-Retry Drop Policy
**Why this approach:**
- **At-least-once delivery**: Messages are redelivered until acknowledged
- **Bounded retries**: After 3 failed attempts, messages are dropped to prevent poison messages
- **Configurable**: Timeout and retry count adjustable via `values.yaml`
- **No complex consensus**: Simpler than distributed commit protocols

### 4. PostgreSQL with TimescaleDB
**Why TimescaleDB over plain PostgreSQL or specialized TSDBs:**
- **10-100x faster time-range queries** via automatic chunking
- **SQL compatibility**: No new query language to learn
- **Hypertables**: Automatic data partitioning by time
- **Compression**: Built-in columnar compression for historical data
- **Ecosystem**: Full PostgreSQL extension ecosystem available

### 5. Patroni for High Availability
**Why Patroni over custom failover scripts:**
- **Production-grade**: Used by GitLab, Zalando, and many enterprises
- **Distributed consensus**: Uses Kubernetes API as DCS, prevents split-brain
- **Automatic failover**: Leader election with fencing guarantees
- **Zero-downtime switchover**: Planned maintenance without service disruption
- **Self-healing**: Automatic standby rejoin with pg_rewind

### 6. Interface-Driven Design
**Why interfaces over concrete implementations:**
- **Testability**: Easy mocking for 97%+ unit test coverage
- **Flexibility**: Swap implementations without code changes
- **Clean architecture**: Clear separation between layers
- **Dependency injection**: Components receive dependencies, don't create them

## 🔍 Monitoring & Observability

### PostgreSQL High Availability with Patroni

The system uses **Patroni** for production-grade PostgreSQL High Availability. Patroni provides distributed consensus using the Kubernetes API as its Distributed Configuration Store (DCS).

**Deploy and manage:**
```bash
# Deploy with Patroni HA (default)
make helm-deploy

# Check cluster status
make patroni-status

# Perform planned switchover (zero-downtime)
make patroni-switchover

```
**Patroni Features:**
- ✅ Distributed consensus (no split-brain)
- ✅ Automatic leader election
- ✅ Self-fencing (old primary demotes itself)
- ✅ Automatic standby rejoin with pg_rewind
- ✅ REST API for cluster management
- ✅ Zero-downtime planned switchover

**Configuration (values.yaml):**
```yaml
timescaledb:
  replicas: 3           # 1 primary + 2 standbys
  patroni:
    enabled: true       # Patroni is the default and only HA method
```

**Patroni REST API:**
```bash
# Cluster status
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- curl -s localhost:8008/cluster

# Current leader
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- curl -s localhost:8008/leader

# Health check
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- curl -s localhost:8008/health
```

**Failover behavior:**
| Event | Recovery Time | Data Loss |
|-------|---------------|-----------|
| Primary pod crash | ~15-30 seconds | None (committed transactions) |
| Primary node failure | ~15-30 seconds | None (committed transactions) |
| Planned switchover | Zero downtime | None |

**Documentation:**
- [Failover Guide](docs/FAILOVER-GUIDE.md) - Complete failover workflow and troubleshooting


### Queue Statistics

Query queue health via gRPC:
```bash
# Using grpcurl
grpcurl -plaintext localhost:50051 queue.MessageQueue/Health

```
Response includes:
- Queue size
- Pending acknowledgments
- Total rows
- Processed rows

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
This error occurs when the API or collector starts before the database schema is initialized. although it is fixed.

**Solution:**
```bash
# Restart the affected deployments
kubectl rollout restart deployment/telemetry-api -n telemetry
kubectl rollout restart deployment/telemetry-collector -n telemetry
```

The services will reconnect and the schema will be initialized automatically.

## ⚠️ In-Memory Message Queue Limitations

The custom message queue is **in-memory only** and has the following important characteristics:

### Message Retry and Drop Policy

Messages that fail processing are automatically retried up to **3 times** before being dropped.
```yaml
# Configuration in deployments/helm/telemetry-pipeline/values.yaml
queue:
  config:
    ackTimeout: "30s"    # Time to wait for acknowledgment
    maxRetries: 3        # Attempts before dropping message
```

**Retry flow:**
1. Consumer receives message, starts `ackTimeout` countdown
2. If no ACK received within timeout → message requeued, `retryCount++`
3. After 3 failed attempts (`retryCount >= maxRetries`) → message **dropped permanently**
4. Dropped messages are tracked in `total_dropped` metric

**Check dropped messages:**
```bash
grpcurl -plaintext -proto pkg/proto/queue.proto localhost:50051 queue.MessageQueue/Health
# Response includes: "totalDropped": "0"
```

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
| Message fails 3 times | Message is **dropped** (logged in `total_dropped` metric) |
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
├── test/                 # Unit tests and system tests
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

- TimescaleDB for time-series optimization
- gRPC team for excellent RPC framework
- Go community for amazing tools and libraries

---
