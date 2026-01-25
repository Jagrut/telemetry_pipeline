# PostgreSQL HA Failover Guide

## Overview

This document explains the automatic failover mechanism implemented for the GPU Telemetry Pipeline's PostgreSQL/TimescaleDB High Availability (HA) cluster.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                            │
│                                                                  │
│  ┌──────────────────┐     ┌──────────────────┐                  │
│  │  Failover        │     │  Primary Service │                  │
│  │  Monitor         │────▶│  (ClusterIP)     │                  │
│  │  (Deployment)    │     └────────┬─────────┘                  │
│  └──────────────────┘              │                            │
│           │                        │ Selector Update            │
│           │ Health Checks          ▼                            │
│           │              ┌─────────────────┐                    │
│           ▼              │                 │                    │
│  ┌────────────────┐      │   Pod-0         │◄── Streaming       │
│  │ pg_isready     │─────▶│   (Primary)     │    Replication     │
│  │ every 5s       │      │                 │         │          │
│  └────────────────┘      └─────────────────┘         │          │
│                                   ▲                  │          │
│                                   │                  ▼          │
│                          ┌────────┴────────┐  ┌─────────────┐   │
│                          │                 │  │             │   │
│                          │   Pod-1         │  │   Pod-2     │   │
│                          │   (Standby)     │  │   (Standby) │   │
│                          │                 │  │             │   │
│                          └─────────────────┘  └─────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Failover Workflow

### Normal Operation

1. **Primary (Pod-0)** handles all write operations
2. **Standbys (Pod-1, Pod-2)** replicate via PostgreSQL streaming replication
3. **Failover Monitor** checks primary health every 5 seconds
4. **Collectors** write telemetry data to primary via the Primary Service

### Failure Detection & Failover

```
Timeline:
─────────────────────────────────────────────────────────────────────────────▶

T+0s     T+5s     T+10s    T+15s    T+20s    T+25s    T+30s
  │        │        │        │        │        │        │
  ▼        ▼        ▼        ▼        ▼        ▼        ▼
Primary  Check 1  Check 2  Check 3  Failover  Promote  Service
 Dies    FAIL     FAIL     FAIL     START    Standby   Updated
                                      │         │         │
                                      └─────────┴─────────┘
                                       ~15-20 seconds total
```

### Step-by-Step Failover Process

#### Phase 1: Failure Detection
```
[Failover Monitor] Primary health check: pg_isready -h pod-0 -p 5432
[Failover Monitor] Check 1/3 FAILED
[Failover Monitor] Check 2/3 FAILED  
[Failover Monitor] Check 3/3 FAILED - Initiating failover
```

#### Phase 2: Standby Promotion
```
[Failover Monitor] Finding healthy standby...
[Failover Monitor] Pod-1 is healthy and in recovery mode
[Failover Monitor] Executing: SELECT pg_promote() on Pod-1
[Failover Monitor] Waiting for promotion to complete...
[Failover Monitor] Pod-1 is now PRIMARY (pg_is_in_recovery = false)
```

#### Phase 3: Service Update
```
[Failover Monitor] Patching primary service selector...
[Failover Monitor] kubectl patch service telemetry-pipeline-timescaledb \
                   --type='json' \
                   -p='[{"op":"replace","path":"/spec/selector/statefulset.kubernetes.io~1pod-name","value":"telemetry-pipeline-timescaledb-1"}]'
[Failover Monitor] Service updated to point to Pod-1
```

#### Phase 4: Application Reconnection
```
[Collector] ERROR: connection refused to Pod-0
[Collector] FAILED_WRITE: ID=msg-123, GPU=0, UUID=GPU-xxx - will be reassigned
[Collector] Reconnecting to primary service...
[Collector] Connected to new primary (Pod-1)
[Collector] SUCCESS: Saved 10 telemetry entries to database
```

## Message Reassignment During Failover

When the database becomes unavailable, messages are automatically reassigned:

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Queue     │     │  Collector  │     │  Database   │
└──────┬──────┘     └──────┬──────┘     └──────┬──────┘
       │                   │                   │
       │ 1. Consume        │                   │
       │ ─────────────────▶│                   │
       │                   │                   │
       │                   │ 2. Write          │
       │                   │ ─────────────────▶│ FAILS!
       │                   │                   │ (Primary down)
       │                   │                   │
       │                   │ 3. No ACK sent    │
       │                   │   (30s timeout)   │
       │                   │                   │
       │ 4. Reassign       │                   │
       │ ◀─────────────────│                   │
       │   (after timeout) │                   │
       │                   │                   │
       │ 5. Redeliver      │                   │
       │ ─────────────────▶│                   │
       │                   │                   │
       │                   │ 6. Write          │
       │                   │ ─────────────────▶│ SUCCESS!
       │                   │                   │ (New primary)
       │                   │                   │
       │ 7. ACK            │                   │
       │ ◀─────────────────│                   │
       │                   │                   │
```

### Key Points

1. **No message loss**: Unacknowledged messages are reassigned after timeout
2. **At-least-once delivery**: Messages may be redelivered (handled by `ON CONFLICT DO NOTHING`)
3. **Configurable timeout**: Default 30 seconds (`queue.ackTimeout`)
4. **Max retries**: Messages dropped after 3 failed attempts (`queue.maxRetries`)

## Configuration

### values.yaml

```yaml
timescaledb:
  replicas: 3                    # 1 primary + 2 standbys
  failover:
    enabled: true                # Enable automatic failover
    checkInterval: 5             # Seconds between health checks
    failureThreshold: 3          # Consecutive failures before failover

queue:
  config:
    ackTimeout: "30s"            # Time before unacked messages reassigned
    maxRetries: 3                # Max reassignment attempts
```

## Testing Failover

### Automated Test

```bash
# Run comprehensive failover test
make test-failover

# The script will:
# 1. Verify prerequisites (replicas, failover monitor)
# 2. Insert test data for integrity verification
# 3. Delete primary pod to simulate failure
# 4. Monitor failover progress
# 5. Verify data integrity and message reassignment
# 6. Confirm original pod rejoins as standby
```

### Manual Test

```bash
# Watch failover monitor logs (in terminal 1)
kubectl logs -f deployment/telemetry-pipeline-failover-monitor -n telemetry

# Watch collector logs (in terminal 2)
kubectl logs -f -l app=telemetry-collector -n telemetry

# Delete primary pod (in terminal 3)
kubectl delete pod telemetry-pipeline-timescaledb-0 -n telemetry

# Verify new primary
kubectl exec -n telemetry telemetry-pipeline-timescaledb-1 -- \
  psql -U telemetry -d telemetry -c "SELECT pg_is_in_recovery();"
# Should return 'f' (false = primary)
```

## Monitoring

### Check Cluster Status

```bash
# View all TimescaleDB pods
kubectl get pods -n telemetry -l app=timescaledb

# Check which pod is primary
for i in 0 1 2; do
  echo -n "Pod-$i: "
  kubectl exec -n telemetry telemetry-pipeline-timescaledb-$i -- \
    psql -U telemetry -d telemetry -tAc "SELECT CASE WHEN pg_is_in_recovery() THEN 'STANDBY' ELSE 'PRIMARY' END;" 2>/dev/null || echo "DOWN"
done

# Check replication status (from primary)
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- \
  psql -U telemetry -d telemetry -c "SELECT client_addr, state, sent_lsn, replay_lsn FROM pg_stat_replication;"

# Check service endpoint
kubectl get endpoints telemetry-pipeline-timescaledb -n telemetry
```

### Check Failover Monitor

```bash
# View failover monitor logs
kubectl logs deployment/telemetry-pipeline-failover-monitor -n telemetry --tail=100

# Check monitor is running
kubectl get deployment telemetry-pipeline-failover-monitor -n telemetry
```

## Recovery Scenarios

| Scenario | Recovery Time | Data Loss | Notes |
|----------|---------------|-----------|-------|
| Primary pod crash | ~20-30 seconds | None | Automatic failover |
| Primary node failure | ~20-30 seconds | None | Pod rescheduled + failover |
| Network partition | Manual intervention may be required | None | Risk of split-brain |
| All standbys down | No failover possible | None | Primary continues alone |
| Storage failure | Depends on storage class | Possible | Requires backup restore |

## Limitations of Current Implementation

See [PATRONI-COMPARISON.md](./PATRONI-COMPARISON.md) for a detailed comparison with production-grade solutions.

### Summary

| Feature | Current Implementation | Patroni |
|---------|----------------------|---------|
| Leader election | Service selector patch | Distributed consensus (etcd/ZK) |
| Split-brain protection | None | Fencing, consensus-based |
| Automatic standby rejoin | Manual | Automatic with pg_rewind |
| Configuration management | Manual | Automatic, dynamic |
| Monitoring | Custom logs | Prometheus metrics built-in |

## Troubleshooting

### Failover Not Triggered

```bash
# Check failover monitor is running
kubectl get pods -n telemetry -l app=timescaledb-failover

# Check RBAC permissions
kubectl auth can-i patch services -n telemetry --as=system:serviceaccount:telemetry:telemetry-pipeline-failover-sa
```

### Collectors Not Reconnecting

```bash
# Check collector logs for connection errors
kubectl logs -l app=telemetry-collector -n telemetry --tail=100 | grep -E "(ERROR|FAILED|connection)"

# Restart collectors to force reconnection
kubectl rollout restart deployment/telemetry-collector -n telemetry
```

### Data Integrity Issues

```bash
# Check telemetry count
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- \
  psql -U telemetry -d telemetry -c "SELECT COUNT(*) FROM telemetry;"

# Check for duplicate handling
kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- \
  psql -U telemetry -d telemetry -c "SELECT id, COUNT(*) FROM telemetry GROUP BY id HAVING COUNT(*) > 1;"
```
