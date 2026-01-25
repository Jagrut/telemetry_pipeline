# SCRAM-SHA-256 Authentication in GPU Telemetry Pipeline

## Overview

SCRAM-SHA-256 (Salted Challenge Response Authentication Mechanism with SHA-256) is a modern, secure authentication method for PostgreSQL. It replaces the older MD5 authentication and provides better security through:

1. **Salted passwords**: Prevents rainbow table attacks
2. **Challenge-response**: Server never sees the actual password
3. **Channel binding**: Prevents man-in-the-middle attacks
4. **SHA-256 hashing**: Modern cryptographic hash function

## Where SCRAM-SHA-256 is Configured

### 1. PostgreSQL Host-Based Authentication (pg_hba.conf)

**File**: `/deployments/helm/telemetry-pipeline/templates/timescaledb-configmap.yaml`

```yaml
# Lines 47-60: Host-based authentication configuration
pg_hba.conf: |
  # TYPE  DATABASE        USER            ADDRESS                 METHOD
  # Local connections - trust for internal pod access
  local   all             all                                     trust
  # IPv4 local connections - trust for localhost
  host    all             all             127.0.0.1/32            trust
  
  # IPv4 connections from Kubernetes cluster - SCRAM-SHA-256
  host    all             all             10.0.0.0/8              scram-sha-256    # Line 54
  host    all             all             172.16.0.0/12           scram-sha-256    # Line 55
  host    all             all             192.168.0.0/16          scram-sha-256    # Line 56
  
  # Replication connections - SCRAM-SHA-256
  host    replication     replicator    10.0.0.0/8              scram-sha-256    # Line 58
  host    replication     replicator    172.16.0.0/12           scram-sha-256    # Line 59
  host    replication     replicator    192.168.0.0/16          scram-sha-256    # Line 60
```

**Line-by-line explanation:**

| Line | Rule | Explanation |
|------|------|-------------|
| 50 | `local all all trust` | Unix socket connections from within the same pod are trusted (no password required) |
| 52 | `host all all 127.0.0.1/32 trust` | TCP connections from localhost are trusted |
| 54 | `host all all 10.0.0.0/8 scram-sha-256` | All TCP connections from `10.x.x.x` (Kubernetes pod network) require SCRAM-SHA-256 auth |
| 55 | `host all all 172.16.0.0/12 scram-sha-256` | All TCP connections from `172.16-31.x.x` (Docker default network) require SCRAM-SHA-256 auth |
| 56 | `host all all 192.168.0.0/16 scram-sha-256` | All TCP connections from `192.168.x.x` (private network) require SCRAM-SHA-256 auth |
| 58-60 | `host replication replicator <CIDR> scram-sha-256` | Replication connections from standby nodes require SCRAM-SHA-256 auth |

### 2. Password Storage in PostgreSQL

When a user is created with `CREATE ROLE ... PASSWORD 'xxx'`, PostgreSQL 18 (default since PG14) stores the password using SCRAM-SHA-256 format:

```
SCRAM-SHA-256$<iterations>:<salt>$<StoredKey>:<ServerKey>
```

**File**: `/deployments/helm/telemetry-pipeline/templates/timescaledb-configmap.yaml` (Lines 70-77)

```sql
-- Creating the replication user with password
CREATE ROLE replicator WITH REPLICATION LOGIN PASSWORD 'replicator123';
```

PostgreSQL automatically hashes this password using SCRAM-SHA-256.

### 3. Client Connection (Go Application)

**File**: `/internal/storage/postgres.go`

```go
// Line 42: Opening database connection
db, err = sql.Open("postgres", databaseURL)
```

The `databaseURL` contains credentials in the format:
```
postgres://telemetry:telemetry@<host>:5432/telemetry?sslmode=disable
          ^^^^^^^^^ ^^^^^^^^
          username  password
```

**How SCRAM-SHA-256 handshake works:**

1. **Client connects** to PostgreSQL (line 42)
2. **Server sends** AuthenticationSASL message with supported methods (SCRAM-SHA-256)
3. **Client chooses** SCRAM-SHA-256 and sends client-first-message
4. **Server responds** with server-first-message (contains salt, iteration count)
5. **Client computes**:
   - SaltedPassword = PBKDF2(password, salt, iteration_count)
   - ClientKey = HMAC(SaltedPassword, "Client Key")
   - StoredKey = SHA256(ClientKey)
   - ClientSignature = HMAC(StoredKey, AuthMessage)
   - ClientProof = ClientKey XOR ClientSignature
6. **Client sends** client-final-message with ClientProof
7. **Server verifies** by computing its own ClientProof and comparing
8. **Server sends** server-final-message with ServerSignature
9. **Client verifies** ServerSignature (mutual authentication)

### 4. lib/pq Driver Support

**File**: `/internal/storage/postgres.go` (Line 9)

```go
import (
    _ "github.com/lib/pq"  // PostgreSQL driver with SCRAM-SHA-256 support
)
```

The `lib/pq` driver (v1.10+) fully supports SCRAM-SHA-256 authentication. When the server requests SCRAM-SHA-256, the driver automatically handles the challenge-response protocol.

### 5. Replication Authentication

**File**: `/deployments/helm/telemetry-pipeline/templates/timescaledb-statefulset.yaml` (Lines 63-66)

```bash
# Standby pods use pg_basebackup with SCRAM-SHA-256 auth
PGPASSWORD={{ .Values.timescaledb.auth.replicationPassword }} pg_basebackup \
  -h $PRIMARY_HOST -p 5432 \
  -U {{ .Values.timescaledb.auth.replicationUsername }} \  # replicator user
  -D $PGDATA -Fp -Xs -P -R
```

The `pg_basebackup` command authenticates using SCRAM-SHA-256 because:
1. The connection comes from a Kubernetes pod IP (10.x.x.x)
2. pg_hba.conf line 58 requires `scram-sha-256` for replication connections
3. The `PGPASSWORD` environment variable provides the password for SCRAM handshake

## Security Benefits

| Feature | MD5 (Legacy) | SCRAM-SHA-256 |
|---------|--------------|---------------|
| Password storage | MD5 hash (weak) | PBKDF2 with salt |
| Rainbow table attack | Vulnerable | Protected (salted) |
| Replay attack | Possible | Prevented (nonce) |
| Channel binding | None | TLS channel binding |
| Man-in-the-middle | Vulnerable | Protected |
| Brute force | Easier | Harder (iterations) |

## Verification

To verify SCRAM-SHA-256 is being used:

```bash
# Connect to the database pod
kubectl exec -it telemetry-pipeline-timescaledb-0 -n telemetry -- bash

# Check password encryption method
psql -U telemetry -d telemetry -c "SHOW password_encryption;"
# Output: scram-sha-256

# Check user password format
psql -U telemetry -d telemetry -c "SELECT rolname, rolpassword FROM pg_authid WHERE rolname='telemetry';"
# Output shows SCRAM-SHA-256$... format
```

## Connection Flow Diagram

```
┌─────────────┐                    ┌──────────────────┐
│  Go App     │                    │   PostgreSQL     │
│  (Collector)│                    │   (TimescaleDB)  │
└──────┬──────┘                    └────────┬─────────┘
       │                                    │
       │ 1. TCP Connect                     │
       │ ──────────────────────────────────>│
       │                                    │
       │ 2. AuthenticationSASL              │
       │    (SCRAM-SHA-256)                 │
       │ <──────────────────────────────────│
       │                                    │
       │ 3. SASLInitialResponse             │
       │    (client-first-message)          │
       │ ──────────────────────────────────>│
       │                                    │
       │ 4. AuthenticationSASLContinue      │
       │    (server-first-message)          │
       │ <──────────────────────────────────│
       │                                    │
       │ 5. SASLResponse                    │
       │    (client-final-message)          │
       │ ──────────────────────────────────>│
       │                                    │
       │ 6. AuthenticationSASLFinal         │
       │    (server-final-message)          │
       │ <──────────────────────────────────│
       │                                    │
       │ 7. AuthenticationOk                │
       │ <──────────────────────────────────│
       │                                    │
       │ 8. Ready for queries               │
       │ <──────────────────────────────────│
```

## Summary

SCRAM-SHA-256 is configured at the PostgreSQL level via `pg_hba.conf` and is transparent to the Go application. The `lib/pq` driver handles the authentication protocol automatically when:

1. The server is configured to use SCRAM-SHA-256 (pg_hba.conf)
2. The password is stored in SCRAM format (automatic in PG14+)
3. The client provides credentials in the connection string

The Go code doesn't need any special handling - it simply provides the password, and the driver + server negotiate SCRAM-SHA-256 authentication automatically.
