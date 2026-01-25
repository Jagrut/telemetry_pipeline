# 🚀 Quick Start Guide

Get the GPU Telemetry Pipeline running in **5 minutes** with automatic setup!

---

## Prerequisites

- Linux system (Ubuntu/Debian recommended)
- Docker installed
- `sudo` access
- Internet connection

**That's it!** The Makefile will install:
- ✅ **Go 1.25** (latest stable release)
- ✅ **protoc** (Protocol Buffer compiler)
- ✅ **KIND** (Kubernetes in Docker)
- ✅ **kubectl** (latest Kubernetes CLI)

All automatically - just run `make setup`!

---

## 🎯 Option 1: KIND Cluster (Kubernetes) - Recommended

### Step 1: Complete Setup (One Command)
```bash
cd /app/go-telemetry-service

# This will:
# - Install Go 1.25
# - Install protoc, KIND, kubectl
# - Download dependencies
# - Generate protobuf code
# - Build binaries
# - Run tests
make setup
```

### Step 2: Deploy to KIND Cluster
```bash
# Create cluster + deploy everything
make kind-setup
```

This will:
1. Create a 4-node KIND cluster (1M + 3W)
2. Build Docker images
3. Load images into KIND
4. Deploy PostgreSQL (with TimescaleDB)
5. Deploy Queue Service
6. Deploy 2 Streamers
7. Deploy 2 Collectors  
8. Deploy API Gateway

**Wait 1-2 minutes for all pods to be ready**, then verify:
```bash
kubectl get pods -n telemetry
```

Expected output:
```
NAME                                  READY   STATUS    RESTARTS   AGE
telemetry-pipeline-timescaledb-0      1/1     Running   0          2m
telemetry-pipeline-timescaledb-1      1/1     Running   0          2m
telemetry-pipeline-timescaledb-2      1/1     Running   0          2m
telemetry-api-xxx                     1/1     Running   0          1m
telemetry-collector-xxx               1/1     Running   0          1m
telemetry-collector-yyy               1/1     Running   0          1m
telemetry-queue-xxx                   1/1     Running   0          1m
telemetry-streamer-xxx                1/1     Running   0          1m
telemetry-streamer-yyy                1/1     Running   0          1m
```

### Step 3: Access the API

The API is automatically exposed on port 8080:

```bash
# Test health endpoint
curl http://localhost:8080/health

# List all GPUs
curl http://localhost:8080/api/v1/gpus

# Get telemetry for a specific GPU (replace UUID)
curl "http://localhost:8080/api/v1/gpus/GPU-5fd4f087-86f3-7a43-b711-4771313afc50/telemetry?limit=5"
```

### Step 4: Monitor Logs

```bash
# View all service logs
make kind-logs

# Or view specific service logs
kubectl logs -f deployment/telemetry-streamer -n telemetry
kubectl logs -f deployment/telemetry-collector -n telemetry
kubectl logs -f deployment/telemetry-api -n telemetry
```

### Step 5: Scale Services

```bash
# Scale streamers to 5 replicas
make kind-scale-streamer
# Enter: 5

# Scale collectors to 3 replicas
make kind-scale-collector
# Enter: 3

# Verify scaling
kubectl get pods -n telemetry
```

### Cleanup
```bash
# Delete deployment but keep cluster
make kind-undeploy

# Delete entire cluster
make kind-delete
```

---
## 🧪 Run Tests

```bash
# Run all unit tests
make test

# Run with coverage
make coverage

# View coverage report
open coverage.html  # or xdg-open coverage.html on Linux

# Run system tests against deployed cluster

make test-system

```
Expected coverage: **97%**
---

## 📊 Verify System is Working

### 1. Check Queue Health
```bash
# Via API
curl http://localhost:8080/health

# Or via grpcurl (if installed)
grpcurl -plaintext localhost:50051 queue.MessageQueue/Health
```

### 2. Monitor Data Flow

**Check streamers are publishing:**
```bash
kubectl logs -n telemetry -l app=telemetry-streamer --tail=20
```
You should see:
```
[streamer-1] Published row 42: GPU 0, UUID GPU-xxx, Value 100
[streamer-2] Published row 43: GPU 1, UUID GPU-yyy, Value 50
```

**Check collectors are saving:**
```bash
kubectl logs -n telemetry -l app=telemetry-collector --tail=20
```
You should see:
```
[collector-1] Received message: ID=telemetry-streamer-1, GPU_ID=6, UUID=GPU-xxx, Model=NVIDIA H100 80GB HBM3, Host=mtv5-dgx1-hgpu-029, Metric=DCGM_FI_DEV_DEC_UTIL, Value=0, Timestamp=2025-07-18T20:42:36Z
[collector-1] Saving batch of 1 messages to database... 
[collector-1] SUCCESS: Saved 1 telemetry entries
[collector-1] ACK: Acknowledged 1 messages
[collector-2] Received message: ID=telemetry-streamer-2, GPU_ID=7, UUID=GPU-yyy, Model=NVIDIA H100 80GB HBM3, Host=mtv5-dgx1-hgpu-029, Metric=DCGM_FI_DEV_DEC_UTIL, Value=0, Timestamp=2025-07-18T20:42:36Z
[collector-2] Saving batch of 1 messages to database... 
[collector-2] SUCCESS: Saved 1 telemetry entries
[collector-2] ACK: Acknowledged 1 messages
```

### 3. API Response Sample

```bash
curl http://localhost:8080/api/v1/gpus | jq
```

Expected response (paginated):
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
    "page": 1,
    "page_size": 10,
    "total_count": 8,
    "total_pages": 1
  }
}
```

---

## 🔧 Common Issues & Solutions

### Issue: "go: command not found"
**Solution:**
```bash
# Source bashrc to load PATH
source ~/.bashrc

# Or manually set PATH
export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin
```

### Issue: "protoc: command not found"
**Solution:**
```bash
make install-tools
```

### Issue: KIND cluster creation fails
**Solution:**
```bash
# Ensure Docker is running
docker ps

# Delete existing cluster
make kind-delete

# Recreate
make kind-create
```

### Issue: Pods stuck in "ImagePullBackOff"
**Solution:**
```bash
# Rebuild and reload images
make docker-build
make kind-load-images
```

### Issue: API returns empty results
**Solution:**
```bash
# Wait 30 seconds for streamers to publish data
sleep 30

```

---

## 📖 Next Steps

1. **Scale the system:**
   ```bash
   make kind-scale-streamer  # Try 5 replicas
   make kind-scale-collector # Try 3 replicas
   ```

2. **Monitor performance:**
   ```bash
   # Watch pods
   kubectl get pods -n telemetry -w
   
   # Monitor logs
   make kind-logs
   ```

3. **Query telemetry data (paginated):**
   ```bash
   # Get specific GPU telemetry with pagination
   GPU_UUID=$(curl -s http://localhost:8080/api/v1/gpus | jq -r '.gpus[0].uuid')
   curl "http://localhost:8080/api/v1/gpus/${GPU_UUID}/telemetry?page=1&limit=10" | jq
   ```
---

## 🎯 Summary

You now have a **GPU telemetry pipeline** running with:

✅ Custom message queue with acknowledgment-based recovery  
✅ Distributed CSV processing with multiple streamers  
✅ Scalable collectors persisting to TimescaleDB  
✅ REST API for querying telemetry data  
✅ Kubernetes deployment with KIND  
✅ 76%+ test coverage  

**Total setup time:** ~5 minutes  

---

## 🆘 Need Help?

Run `make help` to see all available commands:
```bash
make help
```

For detailed documentation, see:
- `README.md` - Architecture and features
- `IMPLEMENTATION_GUIDE.md` - Implementation details
- GitHub Issues (if applicable)

Happy coding! 🚀
