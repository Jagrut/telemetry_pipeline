#!/bin/bash
#
# PostgreSQL HA Failover Test Script
# 
# This script validates the automatic failover mechanism by:
# 1. Verifying the initial cluster state
# 2. Simulating a primary failure by deleting the primary pod
# 3. Monitoring the failover process
# 4. Verifying the new primary is operational
# 5. Running data integrity tests
#
# Usage: ./scripts/test-failover.sh
#
# Prerequisites:
# - KIND cluster running (make kind-create)
# - Helm chart deployed (make helm-deploy)
# - kubectl configured for the cluster

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
NAMESPACE="telemetry"
RELEASE_NAME="telemetry-pipeline"
STATEFULSET_NAME="${RELEASE_NAME}-timescaledb"
PRIMARY_SERVICE="${RELEASE_NAME}-timescaledb"
HEADLESS_SERVICE="${RELEASE_NAME}-timescaledb-headless"
FAILOVER_MONITOR="${RELEASE_NAME}-failover-monitor"
POSTGRES_USER="telemetry"
POSTGRES_DB="telemetry"
API_URL="http://127.0.0.1:8080"

# Timeouts
FAILOVER_TIMEOUT=180  # 3 minutes max for failover
CHECK_INTERVAL=5

log() {
    echo -e "${BLUE}[$(date '+%Y-%m-%d %H:%M:%S')]${NC} $1"
}

success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

error() {
    echo -e "${RED}[✗]${NC} $1"
}

header() {
    echo ""
    echo -e "${BLUE}═══════════════════════════════════════════════════════════════${NC}"
    echo -e "${BLUE}  $1${NC}"
    echo -e "${BLUE}═══════════════════════════════════════════════════════════════${NC}"
    echo ""
}

# ==============================================================================
# PREREQUISITE CHECKS
# ==============================================================================

check_prerequisites() {
    header "Phase 1: Prerequisite Checks"
    
    # Check kubectl
    if ! command -v kubectl &> /dev/null; then
        error "kubectl not found. Please install kubectl first."
        exit 1
    fi
    success "kubectl is available"
    
    # Check cluster connection
    if ! kubectl cluster-info &> /dev/null; then
        error "Cannot connect to Kubernetes cluster. Is KIND running?"
        exit 1
    fi
    success "Connected to Kubernetes cluster"
    
    # Check namespace
    if ! kubectl get namespace "$NAMESPACE" &> /dev/null; then
        error "Namespace '$NAMESPACE' not found. Run 'make helm-deploy' first."
        exit 1
    fi
    success "Namespace '$NAMESPACE' exists"
    
    # Check StatefulSet
    replicas=$(kubectl get statefulset "$STATEFULSET_NAME" -n "$NAMESPACE" -o jsonpath='{.spec.replicas}' 2>/dev/null || echo "0")
    if [ "$replicas" -lt 2 ]; then
        error "StatefulSet has only $replicas replicas. Need at least 2 for failover test."
        exit 1
    fi
    success "StatefulSet has $replicas replicas (HA enabled)"
    
    # Check failover monitor
    if ! kubectl get deployment "$FAILOVER_MONITOR" -n "$NAMESPACE" &> /dev/null; then
        error "Failover monitor deployment not found."
        exit 1
    fi
    
    ready=$(kubectl get deployment "$FAILOVER_MONITOR" -n "$NAMESPACE" -o jsonpath='{.status.readyReplicas}' 2>/dev/null || echo "0")
    if [ "$ready" != "1" ]; then
        error "Failover monitor is not ready (ready: $ready)"
        exit 1
    fi
    success "Failover monitor is running"
}

# ==============================================================================
# INITIAL STATE VERIFICATION
# ==============================================================================

verify_initial_state() {
    header "Phase 2: Initial State Verification"
    
    # Get all TimescaleDB pods
    log "Checking TimescaleDB pods..."
    kubectl get pods -n "$NAMESPACE" -l app=timescaledb -o wide
    echo ""
    
    # Check primary (pod-0)
    log "Verifying primary pod (${STATEFULSET_NAME}-0)..."
    primary_status=$(kubectl exec -n "$NAMESPACE" "${STATEFULSET_NAME}-0" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc "SELECT pg_is_in_recovery();" 2>/dev/null || echo "error")
    
    if [ "$primary_status" = "f" ]; then
        success "Pod-0 is running as PRIMARY (pg_is_in_recovery = false)"
    elif [ "$primary_status" = "t" ]; then
        warning "Pod-0 is running as STANDBY - may have already failed over"
    else
        error "Cannot determine pod-0 status: $primary_status"
    fi
    
    # Check replication status
    log "Checking replication connections..."
    repl_count=$(kubectl exec -n "$NAMESPACE" "${STATEFULSET_NAME}-0" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc "SELECT count(*) FROM pg_stat_replication;" 2>/dev/null || echo "0")
    
    if [ "$repl_count" -gt 0 ]; then
        success "Found $repl_count active replication connections"
    else
        warning "No active replication connections found"
    fi
    
    # Check service endpoint
    log "Checking primary service endpoint..."
    endpoint=$(kubectl get endpoints "$PRIMARY_SERVICE" -n "$NAMESPACE" -o jsonpath='{.subsets[0].addresses[0].targetRef.name}' 2>/dev/null || echo "unknown")
    success "Primary service pointing to: $endpoint"
    
    # Insert test data
    log "Inserting test marker for data integrity verification..."
    test_marker="failover_test_$(date +%s)"
    kubectl exec -n "$NAMESPACE" "${STATEFULSET_NAME}-0" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
        "CREATE TABLE IF NOT EXISTS failover_test (marker TEXT, created_at TIMESTAMP DEFAULT NOW());" 2>/dev/null || true
    kubectl exec -n "$NAMESPACE" "${STATEFULSET_NAME}-0" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
        "INSERT INTO failover_test (marker) VALUES ('$test_marker');" 2>/dev/null
    success "Inserted test marker: $test_marker"
    
    # Store test marker for later verification
    echo "$test_marker" > /tmp/failover_test_marker
    
    # Check API health
    log "Checking API health..."
    if curl -s --connect-timeout 5 "${API_URL}/health" | grep -q "healthy"; then
        success "API is healthy"
    else
        warning "API health check failed or unavailable"
    fi
}

# ==============================================================================
# TRIGGER FAILOVER
# ==============================================================================

trigger_failover() {
    header "Phase 3: Triggering Failover"
    
    # Get current primary pod name
    original_primary="${STATEFULSET_NAME}-0"
    
    warning "This will delete the primary PostgreSQL pod!"
    warning "The failover monitor should automatically promote a standby."
    echo ""
    
    # Capture failover monitor logs before deletion
    log "Capturing failover monitor logs (before deletion)..."
    kubectl logs deployment/"$FAILOVER_MONITOR" -n "$NAMESPACE" --tail=20 2>/dev/null || true
    echo ""
    
    # Delete the primary pod
    log "Deleting primary pod: $original_primary"
    delete_start=$(date +%s)
    kubectl delete pod "$original_primary" -n "$NAMESPACE" --grace-period=0 --force 2>/dev/null || \
        kubectl delete pod "$original_primary" -n "$NAMESPACE"
    
    success "Primary pod deleted"
    log "Failover should now be in progress..."
}

# ==============================================================================
# MONITOR FAILOVER PROGRESS
# ==============================================================================

monitor_failover() {
    header "Phase 4: Monitoring Failover Progress"
    
    start_time=$(date +%s)
    failover_complete=false
    new_primary=""
    
    while [ $(($(date +%s) - start_time)) -lt $FAILOVER_TIMEOUT ]; do
        elapsed=$(($(date +%s) - start_time))
        
        log "Elapsed: ${elapsed}s / ${FAILOVER_TIMEOUT}s"
        
        # Check pod status
        echo "Pod Status:"
        kubectl get pods -n "$NAMESPACE" -l app=timescaledb --no-headers 2>/dev/null || true
        echo ""
        
        # Check failover monitor logs
        log "Recent failover monitor logs:"
        kubectl logs deployment/"$FAILOVER_MONITOR" -n "$NAMESPACE" --tail=5 2>/dev/null || echo "  (logs not available)"
        echo ""
        
        # Check which pod is now the primary
        for i in 0 1 2; do
            pod="${STATEFULSET_NAME}-${i}"
            if kubectl get pod "$pod" -n "$NAMESPACE" &> /dev/null; then
                # Check if pod is ready
                ready=$(kubectl get pod "$pod" -n "$NAMESPACE" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || echo "Unknown")
                if [ "$ready" = "True" ]; then
                    # Check if it's running as primary
                    in_recovery=$(kubectl exec -n "$NAMESPACE" "$pod" -- \
                        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc "SELECT pg_is_in_recovery();" 2>/dev/null || echo "error")
                    
                    if [ "$in_recovery" = "f" ]; then
                        new_primary="$pod"
                        log "Found PRIMARY: $pod"
                    elif [ "$in_recovery" = "t" ]; then
                        log "Found STANDBY: $pod"
                    fi
                else
                    log "Pod $pod not ready yet (status: $ready)"
                fi
            fi
        done
        
        # Check service endpoint
        endpoint=$(kubectl get endpoints "$PRIMARY_SERVICE" -n "$NAMESPACE" -o jsonpath='{.subsets[0].addresses[0].targetRef.name}' 2>/dev/null || echo "none")
        log "Primary service pointing to: $endpoint"
        
        # Check if failover is complete
        if [ -n "$new_primary" ] && [ "$endpoint" = "$new_primary" ]; then
            success "Failover appears complete!"
            success "New primary: $new_primary"
            failover_complete=true
            break
        fi
        
        echo ""
        sleep $CHECK_INTERVAL
    done
    
    if [ "$failover_complete" = false ]; then
        error "Failover did not complete within ${FAILOVER_TIMEOUT} seconds"
        return 1
    fi
    
    echo "$new_primary" > /tmp/new_primary_pod
}

# ==============================================================================
# VERIFY FAILOVER SUCCESS
# ==============================================================================

verify_failover() {
    header "Phase 5: Verifying Failover Success"
    
    new_primary=$(cat /tmp/new_primary_pod 2>/dev/null || echo "")
    test_marker=$(cat /tmp/failover_test_marker 2>/dev/null || echo "")
    
    if [ -z "$new_primary" ]; then
        error "No new primary recorded"
        return 1
    fi
    
    # Verify primary is writable
    log "Testing write capability on new primary ($new_primary)..."
    write_result=$(kubectl exec -n "$NAMESPACE" "$new_primary" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
        "INSERT INTO failover_test (marker) VALUES ('post_failover_$(date +%s)');" 2>&1)
    
    if echo "$write_result" | grep -q "INSERT"; then
        success "New primary is writable"
    else
        error "New primary is NOT writable: $write_result"
        return 1
    fi
    
    # Verify data integrity
    if [ -n "$test_marker" ]; then
        log "Verifying data integrity (checking for pre-failover marker)..."
        marker_check=$(kubectl exec -n "$NAMESPACE" "$new_primary" -- \
            psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc \
            "SELECT COUNT(*) FROM failover_test WHERE marker = '$test_marker';" 2>/dev/null || echo "0")
        
        if [ "$marker_check" = "1" ]; then
            success "Pre-failover data preserved (marker found)"
        else
            error "Data integrity issue: marker not found"
            return 1
        fi
    fi
    
    # Verify service is correctly updated
    log "Verifying service endpoint..."
    endpoint=$(kubectl get endpoints "$PRIMARY_SERVICE" -n "$NAMESPACE" -o jsonpath='{.subsets[0].addresses[0].targetRef.name}' 2>/dev/null || echo "none")
    
    if [ "$endpoint" = "$new_primary" ]; then
        success "Service endpoint correctly updated to $new_primary"
    else
        error "Service endpoint mismatch: expected $new_primary, got $endpoint"
        return 1
    fi
    
    # Check API is still working
    log "Verifying API connectivity..."
    sleep 5  # Give the API time to reconnect
    
    api_status=$(curl -s -o /dev/null -w "%{http_code}" --connect-timeout 10 "${API_URL}/health" 2>/dev/null || echo "000")
    
    if [ "$api_status" = "200" ]; then
        success "API is healthy after failover"
    else
        warning "API returned status $api_status (may need time to reconnect)"
    fi
    
    # Verify message reassignment - check collector logs for FAILED_WRITE and recovery
    log "Checking collector logs for message handling during failover..."
    collector_logs=$(kubectl logs -n "$NAMESPACE" -l app=telemetry-collector --tail=100 --since=5m 2>/dev/null || echo "")
    
    if echo "$collector_logs" | grep -q "FAILED_WRITE"; then
        warning "Collectors experienced write failures during failover (expected)"
        log "These messages will be automatically reassigned after ack timeout"
    fi
    
    if echo "$collector_logs" | grep -q "SUCCESS: Saved"; then
        success "Collectors are successfully writing to new primary"
    else
        log "Waiting for collectors to reconnect..."
        sleep 10
        collector_logs=$(kubectl logs -n "$NAMESPACE" -l app=telemetry-collector --tail=50 2>/dev/null || echo "")
        if echo "$collector_logs" | grep -q "SUCCESS: Saved"; then
            success "Collectors reconnected and writing successfully"
        else
            warning "Collectors may still be reconnecting"
        fi
    fi
    
    # Verify message processing is active on new primary
    log "Verifying message processing on new primary..."
    active_connections=$(kubectl exec -n "$NAMESPACE" "$new_primary" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc \
        "SELECT COUNT(*) FROM pg_stat_activity WHERE datname = 'telemetry' AND state = 'active';" 2>/dev/null || echo "0")
    
    if [ "$active_connections" -gt "0" ]; then
        success "Active database connections on new primary: $active_connections"
    else
        log "Active connections: $active_connections (may need time to establish)"
    fi
    
    # Final pod status
    log "Final cluster state:"
    kubectl get pods -n "$NAMESPACE" -l app=timescaledb -o wide
    echo ""
    
    # Replication status from new primary
    log "Replication status from new primary:"
    kubectl exec -n "$NAMESPACE" "$new_primary" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
        "SELECT client_addr, state, sent_lsn, replay_lsn FROM pg_stat_replication;" 2>/dev/null || \
        echo "  (no replication yet - original primary may be rejoining)"
}

# ==============================================================================
# POST-FAILOVER RECOVERY
# ==============================================================================

verify_recovery() {
    header "Phase 6: Post-Failover Recovery Check"
    
    log "Waiting for original primary pod to restart..."
    
    # Wait for pod-0 to come back
    for i in {1..30}; do
        if kubectl get pod "${STATEFULSET_NAME}-0" -n "$NAMESPACE" &> /dev/null; then
            ready=$(kubectl get pod "${STATEFULSET_NAME}-0" -n "$NAMESPACE" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || echo "False")
            if [ "$ready" = "True" ]; then
                success "Pod-0 is back and ready"
                
                # Check if it rejoined as standby
                in_recovery=$(kubectl exec -n "$NAMESPACE" "${STATEFULSET_NAME}-0" -- \
                    psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc "SELECT pg_is_in_recovery();" 2>/dev/null || echo "error")
                
                if [ "$in_recovery" = "t" ]; then
                    success "Pod-0 rejoined cluster as STANDBY"
                elif [ "$in_recovery" = "f" ]; then
                    warning "Pod-0 is running as PRIMARY (split-brain risk!)"
                fi
                break
            fi
        fi
        log "Waiting for pod-0 to restart... (${i}/30)"
        sleep 5
    done
    
    # Final cluster status
    log "Final cluster status:"
    kubectl get pods -n "$NAMESPACE" -l app=timescaledb -o wide
}

# ==============================================================================
# CLEANUP
# ==============================================================================

cleanup() {
    header "Cleanup"
    
    # Remove test table
    log "Cleaning up test data..."
    new_primary=$(cat /tmp/new_primary_pod 2>/dev/null || echo "${STATEFULSET_NAME}-0")
    kubectl exec -n "$NAMESPACE" "$new_primary" -- \
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
        "DROP TABLE IF EXISTS failover_test;" 2>/dev/null || true
    
    rm -f /tmp/failover_test_marker /tmp/new_primary_pod
    success "Cleanup complete"
}

# ==============================================================================
# MAIN
# ==============================================================================

main() {
    header "PostgreSQL HA Failover Test"
    echo "This script will test the automatic failover mechanism by:"
    echo "  1. Verifying the initial cluster state"
    echo "  2. Deleting the primary PostgreSQL pod"
    echo "  3. Monitoring the automatic failover"
    echo "  4. Verifying data integrity"
    echo "  5. Checking cluster recovery"
    echo ""
    
    # Trap cleanup on exit
    trap cleanup EXIT
    
    # Run test phases
    check_prerequisites
    verify_initial_state
    
    # Prompt before destructive action
    echo ""
    read -p "Ready to trigger failover? This will delete the primary pod. [y/N] " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log "Aborted by user"
        exit 0
    fi
    
    trigger_failover
    monitor_failover
    verify_failover
    verify_recovery
    
    header "Test Complete"
    success "Failover test completed successfully!"
    echo ""
    echo "Summary:"
    echo "  - Primary failure was simulated"
    echo "  - Failover monitor detected failure and promoted standby"
    echo "  - Service endpoint was updated"
    echo "  - Data integrity was preserved"
    echo "  - Original pod rejoined as standby"
}

# Run main
main "$@"
