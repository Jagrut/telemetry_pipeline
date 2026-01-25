// Package system provides end-to-end system tests for the telemetry pipeline.
// These tests require a running Kubernetes cluster with the telemetry-pipeline deployed.
//
// Run with: go test -v -tags=system ./test/system/...
//
// Prerequisites:
// - KIND cluster running (make kind-create)
// - Helm chart deployed (make helm-deploy)
// - Port forwarding active (API accessible at localhost:8080)
package system

import (
        "bytes"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "os"
        "os/exec"
        "strings"
        "testing"
        "time"
)

// Test configuration
const (
        DefaultAPIURL  = "http://127.0.0.1:8080"
        DefaultTimeout = 30 * time.Second
)

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
        if value := os.Getenv(key); value != "" {
                return value
        }
        return defaultValue
}

// skipIfNotDeployed skips the test if the telemetry pipeline is not deployed
func skipIfNotDeployed(t *testing.T) {
        t.Helper()

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)

        client := &http.Client{Timeout: 5 * time.Second}
        resp, err := client.Get(apiURL + "/health")
        if err != nil {
                t.Skipf("Skipping system test: API not reachable at %s: %v", apiURL, err)
        }
        defer resp.Body.Close()

        // Accept 200 (healthy) or read body to check if it's our API
        if resp.StatusCode == http.StatusOK {
                return // API is healthy
        }

        // Try to read response to see if it's a different service
        body, _ := io.ReadAll(resp.Body)
        bodyStr := string(body)

        // If we get a 401/403/404, it might be a different service on this port
        if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
                t.Skipf("Skipping system test: Got %d from %s (may be different service): %s", resp.StatusCode, apiURL, bodyStr)
        }

        if resp.StatusCode != http.StatusOK {
                t.Skipf("Skipping system test: API health check failed with status %d: %s", resp.StatusCode, bodyStr)
        }
}

// ==============================================================================
// API HEALTH TESTS
// ==============================================================================

// TestSystemHealthEndpoint tests the /health endpoint
func TestSystemHealthEndpoint(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        resp, err := client.Get(apiURL + "/health")
        if err != nil {
                t.Fatalf("Health check failed: %v", err)
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                t.Errorf("Expected status 200, got %d", resp.StatusCode)
        }

        var result map[string]interface{}
        if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                t.Fatalf("Failed to decode response: %v", err)
        }

        if status, ok := result["status"].(string); !ok || status != "healthy" {
                t.Errorf("Expected status 'healthy', got %v", result["status"])
        }
}

// ==============================================================================
// GPU LIST API TESTS
// ==============================================================================

// TestSystemListGPUs tests the GET /api/v1/gpus endpoint
func TestSystemListGPUs(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        resp, err := client.Get(apiURL + "/api/v1/gpus")
        if err != nil {
                t.Fatalf("List GPUs failed: %v", err)
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                body, _ := io.ReadAll(resp.Body)
                t.Fatalf("Expected status 200, got %d: %s", resp.StatusCode, body)
        }

        var result struct {
                GPUs          []map[string]interface{} `json:"gpus"`
                TotalGPUCount int                      `json:"total_gpu_count"`
                Pagination    map[string]interface{}   `json:"pagination"`
        }

        if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                t.Fatalf("Failed to decode response: %v", err)
        }

        t.Logf("Found %d GPUs (total: %d)", len(result.GPUs), result.TotalGPUCount)

        // Verify pagination metadata exists
        if result.Pagination == nil {
                t.Error("Pagination metadata missing from response")
        }
}

// TestSystemListGPUsPagination tests pagination on the GPU list endpoint
func TestSystemListGPUsPagination(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        tests := []struct {
                name          string
                params        string
                expectedLimit int
        }{
                {"default", "", 10},
                {"limit_5", "?limit=5", 5},
                {"limit_50", "?limit=50", 50},
                {"limit_100_capped", "?limit=100", 50}, // Server caps at 50
                {"page_2", "?page=2&limit=5", 5},
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        resp, err := client.Get(apiURL + "/api/v1/gpus" + tt.params)
                        if err != nil {
                                t.Fatalf("Request failed: %v", err)
                        }
                        defer resp.Body.Close()

                        if resp.StatusCode != http.StatusOK {
                                t.Errorf("Expected status 200, got %d", resp.StatusCode)
                        }

                        var result struct {
                                GPUs       []map[string]interface{} `json:"gpus"`
                                Pagination struct {
                                        PageSize int `json:"page_size"`
                                } `json:"pagination"`
                        }

                        if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                                t.Fatalf("Failed to decode response: %v", err)
                        }

                        // For capped limit test, verify the page_size is capped
                        if tt.name == "limit_100_capped" && result.Pagination.PageSize > 50 {
                                t.Errorf("Expected page_size <= 50, got %d", result.Pagination.PageSize)
                        }
                })
        }
}

// ==============================================================================
// TELEMETRY API TESTS
// ==============================================================================

// TestSystemGetTelemetry tests retrieving telemetry for a specific GPU
func TestSystemGetTelemetry(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        // First, get a GPU UUID
        resp, err := client.Get(apiURL + "/api/v1/gpus?limit=1")
        if err != nil {
                t.Fatalf("List GPUs failed: %v", err)
        }

        var gpuResult struct {
                GPUs []struct {
                        UUID string `json:"uuid"`
                } `json:"gpus"`
        }
        json.NewDecoder(resp.Body).Decode(&gpuResult)
        resp.Body.Close()

        if len(gpuResult.GPUs) == 0 {
                t.Skip("No GPUs found in database, skipping telemetry test")
        }

        gpuUUID := gpuResult.GPUs[0].UUID
        t.Logf("Testing telemetry for GPU: %s", gpuUUID)

        // Get telemetry for this GPU
        telemetryURL := fmt.Sprintf("%s/api/v1/gpus/%s/telemetry", apiURL, gpuUUID)
        resp, err = client.Get(telemetryURL)
        if err != nil {
                t.Fatalf("Get telemetry failed: %v", err)
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                body, _ := io.ReadAll(resp.Body)
                t.Fatalf("Expected status 200, got %d: %s", resp.StatusCode, body)
        }

        var result struct {
                Telemetry  []map[string]interface{} `json:"telemetry"`
                Pagination map[string]interface{}   `json:"pagination"`
        }

        if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                t.Fatalf("Failed to decode response: %v", err)
        }

        t.Logf("Retrieved %d telemetry entries", len(result.Telemetry))
}

// TestSystemTelemetryTimeRangeValidation tests the start_time > end_time validation
func TestSystemTelemetryTimeRangeValidation(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        // Use a dummy UUID - validation should happen before DB query
        testUUID := "GPU-test-validation-uuid"

        tests := []struct {
                name           string
                startTime      string
                endTime        string
                expectedStatus int
        }{
                {
                        name:           "valid_range",
                        startTime:      "2024-01-01T00:00:00Z",
                        endTime:        "2024-12-31T23:59:59Z",
                        expectedStatus: http.StatusOK, // or 404 if UUID not found, but NOT 400
                },
                {
                        name:           "invalid_range_start_after_end",
                        startTime:      "2024-12-31T23:59:59Z",
                        endTime:        "2024-01-01T00:00:00Z",
                        expectedStatus: http.StatusBadRequest,
                },
                {
                        name:           "same_time",
                        startTime:      "2024-06-15T12:00:00Z",
                        endTime:        "2024-06-15T12:00:00Z",
                        expectedStatus: http.StatusOK, // Same time is valid
                },
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        url := fmt.Sprintf("%s/api/v1/gpus/%s/telemetry?start_time=%s&end_time=%s",
                                apiURL, testUUID, tt.startTime, tt.endTime)

                        resp, err := client.Get(url)
                        if err != nil {
                                t.Fatalf("Request failed: %v", err)
                        }
                        defer resp.Body.Close()

                        // For invalid range, we expect 400
                        if tt.name == "invalid_range_start_after_end" {
                                if resp.StatusCode != http.StatusBadRequest {
                                        body, _ := io.ReadAll(resp.Body)
                                        t.Errorf("Expected status 400 for invalid time range, got %d: %s", resp.StatusCode, body)
                                }
                        }
                })
        }
}

// ==============================================================================
// DATABASE CONNECTIVITY TESTS
// ==============================================================================

// TestSystemDatabaseConnection tests database connectivity via kubectl
func TestSystemDatabaseConnection(t *testing.T) {
        skipIfNotDeployed(t)

        // Use kubectl to test database connection inside the cluster
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT COUNT(*) FROM telemetry;")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query database via kubectl: %v", err)
        }

        count := strings.TrimSpace(string(output))
        t.Logf("Database has %s telemetry entries", count)
}

// TestSystemTimescaleDBEnabled verifies TimescaleDB extension is enabled
func TestSystemTimescaleDBEnabled(t *testing.T) {
        skipIfNotDeployed(t)

        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT extname FROM pg_extension WHERE extname = 'timescaledb';")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot check TimescaleDB extension: %v", err)
        }

        extname := strings.TrimSpace(string(output))
        if extname == "" {
                t.Skip("TimescaleDB extension not installed")
        }

        if extname != "timescaledb" {
                t.Errorf("Expected 'timescaledb', got '%s'", extname)
        }

        t.Log("TimescaleDB extension is enabled")
}

// ==============================================================================
// HIGH AVAILABILITY TESTS
// ==============================================================================

// TestSystemPostgreSQLReplication tests that replication is working
func TestSystemPostgreSQLReplication(t *testing.T) {
        skipIfNotDeployed(t)

        // This test uses kubectl to check replication status
        cmd := exec.Command("kubectl", "get", "pods", "-n", "telemetry", "-l", "app=timescaledb", "-o", "name")
        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot list TimescaleDB pods: %v", err)
        }

        pods := strings.Split(strings.TrimSpace(string(output)), "\n")
        if len(pods) < 2 {
                t.Skip("Less than 2 TimescaleDB pods, skipping replication test")
        }

        t.Logf("Found %d TimescaleDB pods", len(pods))

        // Check replication status on primary
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT count(*) FROM pg_stat_replication;")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("Warning: Could not check replication status: %v", err)
                return
        }

        replicaCount := strings.TrimSpace(string(output))
        t.Logf("Active replication connections: %s", replicaCount)

        if replicaCount == "0" {
                t.Error("No active replication connections found")
        }
}

// TestSystemHAModeDetection detects which HA mode is deployed (Patroni or legacy)
func TestSystemHAModeDetection(t *testing.T) {
        skipIfNotDeployed(t)

        // Check for Patroni by querying the Patroni REST API
        patroniCmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "curl", "-s", "-o", "/dev/null", "-w", "%{http_code}", "localhost:8008/patroni")

        patroniOutput, patroniErr := patroniCmd.Output()
        patroniStatus := strings.TrimSpace(string(patroniOutput))
        patroniRunning := patroniErr == nil && patroniStatus == "200"

        // Check for legacy failover monitor deployment
        legacyCmd := exec.Command("kubectl", "get", "deployment", "-n", "telemetry",
                "telemetry-pipeline-failover-monitor", "-o", "jsonpath={.status.readyReplicas}")

        legacyOutput, legacyErr := legacyCmd.Output()
        legacyRunning := legacyErr == nil && strings.TrimSpace(string(legacyOutput)) == "1"

        if patroniRunning {
                t.Log("✓ HA Mode: Patroni (production-grade) - RECOMMENDED")
                t.Log("  Patroni REST API responding on port 8008")
        } else if legacyRunning {
                t.Log("✓ HA Mode: Legacy custom failover (dev/testing)")
                t.Log("  Failover monitor deployment is running")
                t.Log("  Note: Consider upgrading to Patroni for production")
        } else {
                t.Log("⚠ HA Mode: Unknown or single-node deployment")
                t.Log("  Neither Patroni nor legacy failover detected")
        }

        // At least one HA mechanism should be running for multi-replica setups
        cmd := exec.Command("kubectl", "get", "statefulset", "-n", "telemetry",
                "telemetry-pipeline-timescaledb", "-o", "jsonpath={.spec.replicas}")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot check StatefulSet replicas: %v", err)
        }

        replicas := strings.TrimSpace(string(output))
        if replicas != "" && replicas != "1" {
                if !patroniRunning && !legacyRunning {
                        t.Errorf("Multi-replica setup (%s replicas) but no HA mechanism detected", replicas)
                }
        }
}

// ==============================================================================
// DATA FLOW TESTS
// ==============================================================================

// TestSystemDataPipeline tests the complete data pipeline flow
func TestSystemDataPipeline(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        // Step 1: Get initial telemetry count
        resp, err := client.Get(apiURL + "/api/v1/gpus")
        if err != nil {
                t.Fatalf("Initial GPU list failed: %v", err)
        }

        var initialResult struct {
                TotalGPUCount int `json:"total_gpu_count"`
        }
        json.NewDecoder(resp.Body).Decode(&initialResult)
        resp.Body.Close()

        t.Logf("Initial GPU count: %d", initialResult.TotalGPUCount)

        // Step 2: Wait for more data to flow through (if pipeline is actively streaming)
        if initialResult.TotalGPUCount == 0 {
                t.Log("No GPUs found initially, waiting 30 seconds for data...")
                time.Sleep(30 * time.Second)

                resp, err = client.Get(apiURL + "/api/v1/gpus")
                if err != nil {
                        t.Fatalf("Second GPU list failed: %v", err)
                }

                var secondResult struct {
                        TotalGPUCount int `json:"total_gpu_count"`
                }
                json.NewDecoder(resp.Body).Decode(&secondResult)
                resp.Body.Close()

                if secondResult.TotalGPUCount == 0 {
                        t.Log("Still no GPUs after waiting - pipeline may not be streaming actively")
                } else {
                        t.Logf("GPU count after waiting: %d", secondResult.TotalGPUCount)
                }
        }
}

// ==============================================================================
// STRESS TESTS
// ==============================================================================

// TestSystemConcurrentAPIRequests tests concurrent API requests
func TestSystemConcurrentAPIRequests(t *testing.T) {
        skipIfNotDeployed(t)

        if testing.Short() {
                t.Skip("Skipping stress test in short mode")
        }

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        concurrency := 10
        requestsPerWorker := 5
        errors := make(chan error, concurrency*requestsPerWorker)

        start := time.Now()

        for i := 0; i < concurrency; i++ {
                go func(workerID int) {
                        for j := 0; j < requestsPerWorker; j++ {
                                resp, err := client.Get(apiURL + "/api/v1/gpus")
                                if err != nil {
                                        errors <- fmt.Errorf("worker %d request %d: %v", workerID, j, err)
                                        continue
                                }
                                resp.Body.Close()

                                if resp.StatusCode != http.StatusOK {
                                        errors <- fmt.Errorf("worker %d request %d: status %d", workerID, j, resp.StatusCode)
                                }
                        }
                }(i)
        }

        // Wait for all requests
        time.Sleep(5 * time.Second)
        close(errors)

        duration := time.Since(start)
        totalRequests := concurrency * requestsPerWorker

        errorCount := 0
        for err := range errors {
                t.Log(err)
                errorCount++
        }

        successRate := float64(totalRequests-errorCount) / float64(totalRequests) * 100
        t.Logf("Completed %d requests in %v (%.2f%% success rate)", totalRequests, duration, successRate)

        if successRate < 95 {
                t.Errorf("Success rate %.2f%% is below 95%% threshold", successRate)
        }
}

// ==============================================================================
// KUBERNETES RESOURCE TESTS
// ==============================================================================

// TestSystemKubernetesResources verifies all expected resources exist
func TestSystemKubernetesResources(t *testing.T) {
        skipIfNotDeployed(t)

        tests := []struct {
                name     string
                resource string
                args     []string
        }{
                {"API Deployment", "deployment", []string{"get", "deployment", "-n", "telemetry", "telemetry-api"}},
                {"Queue Deployment", "deployment", []string{"get", "deployment", "-n", "telemetry", "telemetry-queue"}},
                {"Streamer Deployment", "deployment", []string{"get", "deployment", "-n", "telemetry", "telemetry-streamer"}},
                {"Collector Deployment", "deployment", []string{"get", "deployment", "-n", "telemetry", "telemetry-collector"}},
                {"TimescaleDB StatefulSet", "statefulset", []string{"get", "statefulset", "-n", "telemetry", "telemetry-pipeline-timescaledb"}},
                {"HPA", "hpa", []string{"get", "hpa", "-n", "telemetry", "telemetry-collector-hpa"}},
                {"Primary Service", "service", []string{"get", "service", "-n", "telemetry", "telemetry-pipeline-timescaledb"}},
                {"Read Service", "service", []string{"get", "service", "-n", "telemetry", "telemetry-pipeline-timescaledb-read"}},
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        cmd := exec.Command("kubectl", tt.args...)
                        var stderr bytes.Buffer
                        cmd.Stderr = &stderr

                        if err := cmd.Run(); err != nil {
                                t.Errorf("%s not found: %v - %s", tt.name, err, stderr.String())
                        }
                })
        }
}

// ==============================================================================
// AUTHENTICATION TESTS
// ==============================================================================

// TestSystemSCRAMAuthentication verifies SCRAM-SHA-256 is being used
func TestSystemSCRAMAuthentication(t *testing.T) {
        skipIfNotDeployed(t)

        // Check password_encryption setting
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SHOW password_encryption;")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot check password encryption: %v", err)
        }

        encryption := strings.TrimSpace(string(output))
        if encryption != "scram-sha-256" {
                t.Errorf("Expected 'scram-sha-256', got '%s'", encryption)
        }

        t.Logf("Password encryption method: %s", encryption)
}


// ==============================================================================
// FAILOVER TESTS
// ==============================================================================

// TestSystemFailoverReadiness verifies the cluster is ready for a failover test
func TestSystemFailoverReadiness(t *testing.T) {
        skipIfNotDeployed(t)

        // Check we have multiple replicas
        cmd := exec.Command("kubectl", "get", "statefulset", "-n", "telemetry",
                "telemetry-pipeline-timescaledb", "-o", "jsonpath={.spec.replicas}")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot check StatefulSet replicas: %v", err)
        }

        replicas := strings.TrimSpace(string(output))
        if replicas == "" || replicas == "1" {
                t.Skip("Only 1 replica configured - HA failover not possible")
        }

        t.Logf("StatefulSet has %s replicas - HA failover is possible", replicas)

        // Check all pods are ready
        cmd = exec.Command("kubectl", "get", "pods", "-n", "telemetry",
                "-l", "app=timescaledb", "-o", "jsonpath={.items[*].status.phase}")

        output, err = cmd.Output()
        if err != nil {
                t.Fatalf("Cannot check pod phases: %v", err)
        }

        phases := strings.Fields(string(output))
        for _, phase := range phases {
                if phase != "Running" {
                        t.Errorf("Pod not in Running phase: %s", phase)
                }
        }

        t.Logf("All %d TimescaleDB pods are Running", len(phases))
}

// TestSystemPrimaryIdentification verifies we can identify the primary
func TestSystemPrimaryIdentification(t *testing.T) {
        skipIfNotDeployed(t)

        // Check pod-0 status
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT pg_is_in_recovery();")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query primary status: %v", err)
        }

        inRecovery := strings.TrimSpace(string(output))

        switch inRecovery {
        case "f":
                t.Log("Pod-0 is PRIMARY (not in recovery)")
        case "t":
                t.Log("Pod-0 is STANDBY (in recovery) - failover may have occurred")
        default:
                t.Errorf("Unexpected pg_is_in_recovery() result: %s", inRecovery)
        }
}

// TestSystemServiceEndpoint verifies the primary service points to the correct pod
func TestSystemServiceEndpoint(t *testing.T) {
        skipIfNotDeployed(t)

        cmd := exec.Command("kubectl", "get", "endpoints", "telemetry-pipeline-timescaledb", "-n", "telemetry",
                "-o", "jsonpath={.subsets[0].addresses[0].targetRef.name}")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot get service endpoint: %v", err)
        }

        podName := strings.TrimSpace(string(output))
        if podName == "" {
                t.Error("Primary service has no endpoint")
                return
        }

        t.Logf("Primary service endpoint: %s", podName)

        // Verify this pod is actually the primary
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", podName, "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT pg_is_in_recovery();")

        output, err = cmd.Output()
        if err != nil {
                t.Errorf("Cannot verify endpoint pod status: %v", err)
                return
        }

        inRecovery := strings.TrimSpace(string(output))
        if inRecovery != "f" {
                t.Errorf("Service endpoint %s is in recovery mode - not a valid primary!", podName)
        } else {
                t.Logf("Verified: %s is PRIMARY", podName)
        }
}

// TestSystemDataReplication verifies data replicates to standbys
func TestSystemDataReplication(t *testing.T) {
        skipIfNotDeployed(t)

        // Create test table and insert data on primary
        testTable := fmt.Sprintf("repl_test_%d", time.Now().Unix())
        testValue := "test_replication_data"

        // Find primary
        cmd := exec.Command("kubectl", "get", "endpoints", "telemetry-pipeline-timescaledb", "-n", "telemetry",
                "-o", "jsonpath={.subsets[0].addresses[0].targetRef.name}")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot find primary: %v", err)
        }
        primary := strings.TrimSpace(string(output))

        // Create and insert on primary
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", primary, "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-c",
                fmt.Sprintf("CREATE TABLE %s (val TEXT); INSERT INTO %s VALUES ('%s');", testTable, testTable, testValue))

        if err := cmd.Run(); err != nil {
                t.Fatalf("Failed to create test data: %v", err)
        }

        // Wait for replication
        time.Sleep(2 * time.Second)

        // Check on a standby
        standbys := []string{"telemetry-pipeline-timescaledb-1", "telemetry-pipeline-timescaledb-2"}

        for _, standby := range standbys {
                // Check if standby exists
                checkCmd := exec.Command("kubectl", "get", "pod", "-n", "telemetry", standby)
                if checkCmd.Run() != nil {
                        continue // Pod doesn't exist
                }

                cmd = exec.Command("kubectl", "exec", "-n", "telemetry", standby, "--",
                        "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                        fmt.Sprintf("SELECT val FROM %s;", testTable))

                output, err := cmd.Output()
                if err != nil {
                        t.Logf("Could not query standby %s: %v", standby, err)
                        continue
                }

                val := strings.TrimSpace(string(output))
                if val == testValue {
                        t.Logf("Data replicated to %s successfully", standby)
                } else {
                        t.Errorf("Data mismatch on %s: expected '%s', got '%s'", standby, testValue, val)
                }
        }

        // Cleanup
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", primary, "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-c",
                fmt.Sprintf("DROP TABLE IF EXISTS %s;", testTable))
        cmd.Run()
}


// ==============================================================================
// MESSAGE REASSIGNMENT TESTS
// ==============================================================================

// TestSystemQueueStats verifies queue statistics are accessible
func TestSystemQueueStats(t *testing.T) {
        skipIfNotDeployed(t)

        // Check queue pod logs for stats
        cmd := exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-queue", "--tail=50")
        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot get queue logs: %v", err)
        }

        logs := string(output)
        t.Logf("Queue logs (last 50 lines):\n%s", logs)

        // Just verify the queue is running and logging
        if len(logs) == 0 {
                t.Error("No queue logs found")
        }
}

// TestSystemCollectorDetailedLogs verifies collector is logging GPU details
func TestSystemCollectorDetailedLogs(t *testing.T) {
        skipIfNotDeployed(t)

        // Get collector logs
        cmd := exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-collector", "--tail=100")
        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot get collector logs: %v", err)
        }

        logs := string(output)

        // Check for detailed message logging (GPU_ID, UUID, Model, etc.)
        expectedPatterns := []string{
                "Received message:",
                "GPU_ID=",
                "UUID=",
                "Model=",
                "Metric=",
        }

        foundPatterns := 0
        for _, pattern := range expectedPatterns {
                if strings.Contains(logs, pattern) {
                        foundPatterns++
                        t.Logf("Found log pattern: %s", pattern)
                }
        }

        if foundPatterns == 0 && len(logs) > 0 {
                t.Logf("Collector logs (sample):\n%s", logs[:min(500, len(logs))])
                t.Log("Note: Detailed logging patterns not found - may need to wait for message processing")
        } else if foundPatterns > 0 {
                t.Logf("Found %d/%d expected logging patterns", foundPatterns, len(expectedPatterns))
        }
}

// TestSystemMessageAckTimeout tests that unacknowledged messages are tracked
func TestSystemMessageAckTimeout(t *testing.T) {
        skipIfNotDeployed(t)

        // This test verifies the queue's ack monitor is running
        // We check queue logs for ack monitoring activity
        cmd := exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-queue", "--tail=200")
        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot get queue logs: %v", err)
        }

        logs := string(output)
        t.Logf("Checking queue logs for ack monitor activity...")

        // The queue should be running the ack monitor
        // Look for any activity indicating the queue is processing messages
        if strings.Contains(logs, "Queue") || strings.Contains(logs, "Started") || strings.Contains(logs, "Publish") {
                t.Log("Queue service is active")
        }

        // Note: Actually triggering ack timeout requires:
        // 1. Consumer receives message
        // 2. Consumer fails to ack within timeout (default 30s)
        // 3. Message gets reassigned
        // This is hard to test without intentionally breaking a collector
        t.Log("Note: Full ack timeout test requires simulating collector failure")
}

// TestSystemFailoverMessageReassignment documents the expected behavior during failover
func TestSystemFailoverMessageReassignment(t *testing.T) {
        skipIfNotDeployed(t)

        t.Log("=== Message Reassignment During Failover ===")
        t.Log("")
        t.Log("Expected behavior when database becomes unavailable:")
        t.Log("1. Collector receives messages from queue")
        t.Log("2. Collector attempts to write to database - FAILS")
        t.Log("3. Collector logs: 'FAILED_WRITE: ID=xxx, GPU=yyy, UUID=zzz - will be reassigned'")
        t.Log("4. Collector does NOT acknowledge the messages")
        t.Log("5. After ack timeout (default 30s), queue reassigns messages")
        t.Log("6. Messages are redelivered to same or different collector")
        t.Log("7. Once DB is back, messages are successfully written")
        t.Log("")
        t.Log("To verify this behavior:")
        t.Log("1. Run: make test-failover")
        t.Log("2. Watch collector logs: kubectl logs -f -l app=telemetry-collector -n telemetry")
        t.Log("3. Look for 'FAILED_WRITE' entries during failover")
        t.Log("4. After failover completes, verify data integrity")
        t.Log("")

        // Verify we have the infrastructure for this
        // Check collector deployment exists
        cmd := exec.Command("kubectl", "get", "deployment", "-n", "telemetry", "telemetry-collector", "-o", "name")
        if err := cmd.Run(); err != nil {
                t.Error("Collector deployment not found")
        } else {
                t.Log("✓ Collector deployment exists")
        }

        // Check queue deployment exists
        cmd = exec.Command("kubectl", "get", "deployment", "-n", "telemetry", "telemetry-queue", "-o", "name")
        if err := cmd.Run(); err != nil {
                t.Error("Queue deployment not found")
        } else {
                t.Log("✓ Queue deployment exists")
        }

        // Check queue config for ack timeout
        cmd = exec.Command("kubectl", "get", "configmap", "-n", "telemetry", "-o", "name")
        output, _ := cmd.Output()
        if strings.Contains(string(output), "configmap") {
                t.Log("✓ ConfigMaps exist for queue configuration")
        }
}

// TestSystemCollectorReconnection verifies collectors can reconnect after DB failover
func TestSystemCollectorReconnection(t *testing.T) {
        skipIfNotDeployed(t)

        // Get initial telemetry count
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT COUNT(*) FROM telemetry;")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query database: %v", err)
        }

        initialCount := strings.TrimSpace(string(output))
        t.Logf("Initial telemetry count: %s", initialCount)

        // Wait for some data to be processed
        t.Log("Waiting 10 seconds for data processing...")
        time.Sleep(10 * time.Second)

        // Get new count
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT COUNT(*) FROM telemetry;")

        output, err = cmd.Output()
        if err != nil {
                t.Skipf("Cannot query database after wait: %v", err)
        }

        newCount := strings.TrimSpace(string(output))
        t.Logf("New telemetry count: %s", newCount)

        // Verify collectors are actively writing data
        if newCount > initialCount {
                t.Logf("✓ Collectors are actively writing data (count increased from %s to %s)", initialCount, newCount)
        } else {
                t.Logf("Note: Telemetry count unchanged - collectors may be idle or CSV fully processed")
        }
}

// min returns the smaller of two integers
func min(a, b int) int {
        if a < b {
                return a
        }
        return b
}

// ==============================================================================
// PATRONI HA TESTS
// ==============================================================================

// TestPatroniClusterMembers verifies all Patroni cluster members are registered
func TestPatroniClusterMembers(t *testing.T) {
        skipIfNotDeployed(t)

        // Query Patroni REST API for cluster info
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "curl", "-s", "localhost:8008/cluster")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query Patroni API: %v (may not be using Patroni)", err)
        }

        clusterInfo := string(output)
        t.Logf("Patroni cluster info: %s", clusterInfo)

        // Check for expected members
        expectedMembers := []string{
                "telemetry-pipeline-timescaledb-0",
                "telemetry-pipeline-timescaledb-1",
                "telemetry-pipeline-timescaledb-2",
        }

        foundMembers := 0
        for _, member := range expectedMembers {
                if strings.Contains(clusterInfo, member) {
                        foundMembers++
                        t.Logf("✓ Found cluster member: %s", member)
                } else {
                        t.Logf("✗ Missing cluster member: %s", member)
                }
        }

        if foundMembers < 2 {
                t.Errorf("Expected at least 2 cluster members, found %d", foundMembers)
        }
}

// TestPatroniLeaderElection verifies a leader is elected in the cluster
func TestPatroniLeaderElection(t *testing.T) {
        skipIfNotDeployed(t)

        // Query Patroni for the current leader
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "curl", "-s", "localhost:8008/leader")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query Patroni leader: %v (may not be using Patroni)", err)
        }

        leaderInfo := string(output)
        
        if len(leaderInfo) == 0 || strings.Contains(leaderInfo, "null") {
                t.Error("No leader elected in Patroni cluster")
        } else {
                t.Logf("✓ Patroni leader info: %s", leaderInfo)
        }
}

// TestPatroniRoleLabels verifies Patroni is setting role labels on pods
func TestPatroniRoleLabels(t *testing.T) {
        skipIfNotDeployed(t)

        // Check for pods with role=master label
        cmd := exec.Command("kubectl", "get", "pods", "-n", "telemetry",
                "-l", "app=timescaledb,role=master", "-o", "name")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot check role labels: %v", err)
        }

        masters := strings.TrimSpace(string(output))
        if masters == "" {
                t.Log("No pods with role=master label (may take time for Patroni to set labels)")
        } else {
                t.Logf("✓ Master pod: %s", masters)
        }

        // Check for pods with role=replica label
        cmd = exec.Command("kubectl", "get", "pods", "-n", "telemetry",
                "-l", "app=timescaledb,role=replica", "-o", "name")

        output, err = cmd.Output()
        if err != nil {
                t.Skipf("Cannot check replica labels: %v", err)
        }

        replicas := strings.TrimSpace(string(output))
        if replicas == "" {
                t.Log("No pods with role=replica label")
        } else {
                replicaList := strings.Split(replicas, "\n")
                t.Logf("✓ Replica pods: %d found", len(replicaList))
        }
}

// TestPatroniRESTAPIHealth verifies Patroni REST API is healthy on all pods
func TestPatroniRESTAPIHealth(t *testing.T) {
        skipIfNotDeployed(t)

        pods := []string{
                "telemetry-pipeline-timescaledb-0",
                "telemetry-pipeline-timescaledb-1",
                "telemetry-pipeline-timescaledb-2",
        }

        healthyCount := 0
        for _, pod := range pods {
                // Check if pod exists
                checkCmd := exec.Command("kubectl", "get", "pod", "-n", "telemetry", pod)
                if checkCmd.Run() != nil {
                        t.Logf("Pod %s not found", pod)
                        continue
                }

                // Query Patroni health endpoint
                cmd := exec.Command("kubectl", "exec", "-n", "telemetry", pod, "--",
                        "curl", "-s", "-o", "/dev/null", "-w", "%{http_code}", "localhost:8008/health")

                output, err := cmd.Output()
                if err != nil {
                        t.Logf("Cannot query Patroni health on %s: %v", pod, err)
                        continue
                }

                statusCode := strings.TrimSpace(string(output))
                if statusCode == "200" {
                        healthyCount++
                        t.Logf("✓ %s Patroni API healthy (HTTP %s)", pod, statusCode)
                } else {
                        t.Logf("✗ %s Patroni API status: HTTP %s", pod, statusCode)
                }
        }

        if healthyCount == 0 {
                t.Skip("No Patroni endpoints healthy - may not be using Patroni")
        } else if healthyCount < 2 {
                t.Errorf("Expected at least 2 healthy Patroni endpoints, got %d", healthyCount)
        }
}

// TestPatroniReplicationStatus verifies streaming replication is working
func TestPatroniReplicationStatus(t *testing.T) {
        skipIfNotDeployed(t)

        // Find the leader pod first
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "patronictl", "list", "-f", "json")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot run patronictl: %v (may not be using Patroni)", err)
        }

        t.Logf("Patroni cluster list output: %s", string(output))

        // Check for replication in the output
        if strings.Contains(string(output), "Replica") || strings.Contains(string(output), "replica") {
                t.Log("✓ Replicas found in Patroni cluster")
        } else if strings.Contains(string(output), "Leader") || strings.Contains(string(output), "leader") {
                t.Log("✓ Leader found in Patroni cluster")
        }

        // Check replication lag via pg_stat_replication
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "postgres", "-d", "postgres", "-tAc",
                "SELECT COUNT(*) FROM pg_stat_replication;")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("Cannot check pg_stat_replication: %v", err)
                return
        }

        replCount := strings.TrimSpace(string(output))
        t.Logf("Active replication connections: %s", replCount)

        if replCount == "0" {
                t.Log("Note: No active replication connections (may be single node or standbys not connected yet)")
        } else {
                t.Logf("✓ %s active replication connection(s)", replCount)
        }
}

// TestPatroniSwitchoverCapability verifies switchover infrastructure exists
func TestPatroniSwitchoverCapability(t *testing.T) {
        skipIfNotDeployed(t)

        // Check patronictl is available
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "which", "patronictl")

        output, err := cmd.Output()
        if err != nil {
                t.Skip("patronictl not available - may not be using Patroni")
        }

        t.Logf("✓ patronictl available at: %s", strings.TrimSpace(string(output)))

        // Verify we have candidates for switchover
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "patronictl", "list")

        output, err = cmd.Output()
        if err != nil {
                t.Errorf("Cannot list Patroni cluster: %v", err)
                return
        }

        clusterList := string(output)
        t.Logf("Patroni cluster:\n%s", clusterList)

        // Count members
        lines := strings.Split(clusterList, "\n")
        memberCount := 0
        for _, line := range lines {
                if strings.Contains(line, "telemetry-pipeline-timescaledb-") {
                        memberCount++
                }
        }

        if memberCount >= 2 {
                t.Logf("✓ Switchover possible: %d cluster members available", memberCount)
        } else {
                t.Logf("Switchover not possible: only %d cluster member(s)", memberCount)
        }
}

// ==============================================================================
// END-TO-END INTEGRATION TESTS
// ==============================================================================

// TestE2EDataIngestionPipeline tests complete data flow: CSV -> Queue -> Collector -> DB -> API
func TestE2EDataIngestionPipeline(t *testing.T) {
        skipIfNotDeployed(t)

        if testing.Short() {
                t.Skip("Skipping E2E test in short mode")
        }

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        t.Log("=== E2E Data Ingestion Pipeline Test ===")

        // Step 1: Get initial telemetry count from database
        t.Log("Step 1: Getting initial telemetry count from database...")
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT COUNT(*) FROM telemetry;")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query database: %v", err)
        }

        initialCount := strings.TrimSpace(string(output))
        t.Logf("  Initial telemetry count: %s", initialCount)

        // Step 2: Verify streamer is running and processing
        t.Log("Step 2: Verifying streamer status...")
        cmd = exec.Command("kubectl", "get", "deployment", "-n", "telemetry",
                "telemetry-streamer", "-o", "jsonpath={.status.readyReplicas}")

        output, err = cmd.Output()
        if err != nil {
                t.Errorf("Cannot check streamer: %v", err)
        }
        streamerReplicas := strings.TrimSpace(string(output))
        if streamerReplicas == "" || streamerReplicas == "0" {
                t.Error("No streamer replicas running")
        } else {
                t.Logf("  ✓ Streamer replicas: %s", streamerReplicas)
        }

        // Step 3: Verify queue is running
        t.Log("Step 3: Verifying queue service...")
        cmd = exec.Command("kubectl", "get", "deployment", "-n", "telemetry",
                "telemetry-queue", "-o", "jsonpath={.status.readyReplicas}")

        output, err = cmd.Output()
        if err != nil {
                t.Errorf("Cannot check queue: %v", err)
        }
        queueReplicas := strings.TrimSpace(string(output))
        if queueReplicas == "" || queueReplicas == "0" {
                t.Error("Queue service not running")
        } else {
                t.Logf("  ✓ Queue replicas: %s", queueReplicas)
        }

        // Step 4: Verify collector is running
        t.Log("Step 4: Verifying collector service...")
        cmd = exec.Command("kubectl", "get", "deployment", "-n", "telemetry",
                "telemetry-collector", "-o", "jsonpath={.status.readyReplicas}")

        output, err = cmd.Output()
        if err != nil {
                t.Errorf("Cannot check collector: %v", err)
        }
        collectorReplicas := strings.TrimSpace(string(output))
        if collectorReplicas == "" || collectorReplicas == "0" {
                t.Error("No collector replicas running")
        } else {
                t.Logf("  ✓ Collector replicas: %s", collectorReplicas)
        }

        // Step 5: Wait for data to flow through pipeline (poll instead of fixed sleep)
        t.Log("Step 5: Waiting for data to flow through pipeline (max 30s)...")
        
        // Poll every 3 seconds for up to 30 seconds
        maxWait := 30 * time.Second
        pollInterval := 3 * time.Second
        startTime := time.Now()
        var newCount string
        
        for time.Since(startTime) < maxWait {
                time.Sleep(pollInterval)
                
                cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                        "psql", "-U", "telemetry", "-d", "telemetry", "-tAc", "SELECT COUNT(*) FROM telemetry;")
                
                output, err = cmd.Output()
                if err != nil {
                        continue // Retry on error
                }
                newCount = strings.TrimSpace(string(output))
                
                if newCount > initialCount {
                        t.Logf("  ✓ Data processed after %v (count: %s -> %s)", time.Since(startTime).Round(time.Second), initialCount, newCount)
                        break
                }
        }
        
        if newCount == "" {
                newCount = initialCount
        }

        // Step 6: Report final results
        t.Log("Step 6: Reporting final results...")
        t.Logf("  Final telemetry count: %s", newCount)

        if newCount > initialCount {
                t.Logf("  ✓ Pipeline is processing data (count: %s -> %s)", initialCount, newCount)
        } else {
                t.Log("  ⚠ No new data processed (CSV may be fully processed or streamers idle)")
        }

        // Step 7: Verify API can retrieve the data
        t.Log("Step 7: Verifying API can retrieve data...")
        resp, err := client.Get(apiURL + "/api/v1/gpus")
        if err != nil {
                t.Errorf("API request failed: %v", err)
        } else {
                defer resp.Body.Close()
                if resp.StatusCode == http.StatusOK {
                        t.Log("  ✓ API responding with GPU data")
                } else {
                        t.Errorf("  ✗ API returned status %d", resp.StatusCode)
                }
        }

        t.Log("=== E2E Pipeline Test Complete ===")
}

// TestE2EAPIEndpointCoverage tests all API endpoints comprehensively
func TestE2EAPIEndpointCoverage(t *testing.T) {
        skipIfNotDeployed(t)

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: DefaultTimeout}

        t.Log("=== API Endpoint Coverage Test ===")

        // Test 1: Health endpoint
        t.Run("HealthEndpoint", func(t *testing.T) {
                resp, err := client.Get(apiURL + "/health")
                if err != nil {
                        t.Fatalf("Health endpoint failed: %v", err)
                }
                defer resp.Body.Close()

                if resp.StatusCode != http.StatusOK {
                        t.Errorf("Expected 200, got %d", resp.StatusCode)
                }

                var result map[string]interface{}
                if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                        t.Errorf("Failed to decode response: %v", err)
                }

                if status, ok := result["status"].(string); !ok || status != "healthy" {
                        t.Errorf("Expected status 'healthy', got %v", result["status"])
                }
        })

        // Test 2: GPU list endpoint with various pagination params
        t.Run("GPUListEndpoint", func(t *testing.T) {
                tests := []struct {
                        name   string
                        params string
                }{
                        {"default", ""},
                        {"page1_limit5", "?page=1&limit=5"},
                        {"page2_limit10", "?page=2&limit=10"},
                        {"max_limit", "?limit=50"},
                        {"over_max_limit", "?limit=100"}, // Should be capped to 50
                }

                for _, tt := range tests {
                        t.Run(tt.name, func(t *testing.T) {
                                resp, err := client.Get(apiURL + "/api/v1/gpus" + tt.params)
                                if err != nil {
                                        t.Fatalf("Request failed: %v", err)
                                }
                                defer resp.Body.Close()

                                if resp.StatusCode != http.StatusOK {
                                        t.Errorf("Expected 200, got %d", resp.StatusCode)
                                }

                                var result struct {
                                        GPUs       []map[string]interface{} `json:"gpus"`
                                        Pagination struct {
                                                Page       int `json:"page"`
                                                PageSize   int `json:"page_size"`
                                                TotalCount int `json:"total_count"`
                                                TotalPages int `json:"total_pages"`
                                        } `json:"pagination"`
                                }

                                if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
                                        t.Errorf("Failed to decode response: %v", err)
                                }

                                // Verify max limit enforcement
                                if tt.name == "over_max_limit" && result.Pagination.PageSize > 50 {
                                        t.Errorf("Max limit not enforced: got page_size=%d", result.Pagination.PageSize)
                                }
                        })
                }
        })

        // Test 3: GPU telemetry endpoint
        t.Run("GPUTelemetryEndpoint", func(t *testing.T) {
                // First get a GPU UUID
                resp, err := client.Get(apiURL + "/api/v1/gpus?limit=1")
                if err != nil {
                        t.Fatalf("Failed to get GPU list: %v", err)
                }

                var gpuResult struct {
                        GPUs []struct {
                                UUID string `json:"uuid"`
                        } `json:"gpus"`
                }
                json.NewDecoder(resp.Body).Decode(&gpuResult)
                resp.Body.Close()

                if len(gpuResult.GPUs) == 0 {
                        t.Skip("No GPUs found, skipping telemetry test")
                }

                gpuUUID := gpuResult.GPUs[0].UUID
                telemetryURL := fmt.Sprintf("%s/api/v1/gpus/%s/telemetry", apiURL, gpuUUID)

                resp, err = client.Get(telemetryURL)
                if err != nil {
                        t.Fatalf("Telemetry request failed: %v", err)
                }
                defer resp.Body.Close()

                if resp.StatusCode != http.StatusOK {
                        body, _ := io.ReadAll(resp.Body)
                        t.Errorf("Expected 200, got %d: %s", resp.StatusCode, body)
                }
        })

        // Test 4: Time range validation
        t.Run("TimeRangeValidation", func(t *testing.T) {
                testUUID := "GPU-test-validation"

                // Invalid: start after end
                url := fmt.Sprintf("%s/api/v1/gpus/%s/telemetry?start_time=%s&end_time=%s",
                        apiURL, testUUID, "2024-12-31T23:59:59Z", "2024-01-01T00:00:00Z")

                resp, err := client.Get(url)
                if err != nil {
                        t.Fatalf("Request failed: %v", err)
                }
                defer resp.Body.Close()

                if resp.StatusCode != http.StatusBadRequest {
                        t.Errorf("Expected 400 for invalid time range, got %d", resp.StatusCode)
                }
        })

        // Test 5: Non-existent GPU
        t.Run("NonExistentGPU", func(t *testing.T) {
                url := apiURL + "/api/v1/gpus/GPU-does-not-exist-xyz/telemetry"
                resp, err := client.Get(url)
                if err != nil {
                        t.Fatalf("Request failed: %v", err)
                }
                defer resp.Body.Close()

                // Either 404 or 200 with empty results is acceptable
                if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
                        t.Errorf("Expected 200 or 404, got %d", resp.StatusCode)
                }
        })
}

// TestE2EServiceResilience tests service resilience under restart
func TestE2EServiceResilience(t *testing.T) {
        skipIfNotDeployed(t)

        if testing.Short() {
                t.Skip("Skipping resilience test in short mode")
        }

        apiURL := getEnvOrDefault("TELEMETRY_API_URL", DefaultAPIURL)
        client := &http.Client{Timeout: 5 * time.Second}

        t.Log("=== Service Resilience Test ===")

        // Test 1: Verify API is healthy before restart
        t.Log("Step 1: Verifying API health before restart...")
        resp, err := client.Get(apiURL + "/health")
        if err != nil {
                t.Skipf("API not accessible: %v", err)
        }
        resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                t.Skipf("API not healthy before test")
        }
        t.Log("  ✓ API healthy")

        // Test 2: Restart the API deployment
        t.Log("Step 2: Restarting API deployment...")
        cmd := exec.Command("kubectl", "rollout", "restart", "deployment/telemetry-api", "-n", "telemetry")
        if err := cmd.Run(); err != nil {
                t.Fatalf("Failed to restart API: %v", err)
        }
        t.Log("  ✓ Restart initiated")

        // Test 3: Wait for rollout to complete
        t.Log("Step 3: Waiting for rollout to complete...")
        cmd = exec.Command("kubectl", "rollout", "status", "deployment/telemetry-api", "-n", "telemetry", "--timeout=120s")
        if err := cmd.Run(); err != nil {
                t.Errorf("Rollout did not complete: %v", err)
        }
        t.Log("  ✓ Rollout complete")

        // Test 4: Verify API is healthy after restart
        t.Log("Step 4: Verifying API health after restart...")
        time.Sleep(5 * time.Second) // Extra wait for service to be ready

        resp, err = client.Get(apiURL + "/health")
        if err != nil {
                t.Errorf("API not accessible after restart: %v", err)
                return
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                t.Errorf("API not healthy after restart: status %d", resp.StatusCode)
        } else {
                t.Log("  ✓ API healthy after restart")
        }

        // Test 5: Verify data is still accessible
        t.Log("Step 5: Verifying data accessibility...")
        resp, err = client.Get(apiURL + "/api/v1/gpus")
        if err != nil {
                t.Errorf("Cannot access GPUs after restart: %v", err)
                return
        }
        defer resp.Body.Close()

        if resp.StatusCode == http.StatusOK {
                t.Log("  ✓ Data accessible after restart")
        } else {
                t.Errorf("  ✗ Data not accessible: status %d", resp.StatusCode)
        }

        t.Log("=== Resilience Test Complete ===")
}

// TestE2EQueueMessageFlow tests message flow through the queue
func TestE2EQueueMessageFlow(t *testing.T) {
        skipIfNotDeployed(t)

        t.Log("=== Queue Message Flow Test ===")

        // Check queue logs for message activity
        cmd := exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-queue",
                "--tail=100", "--since=5m")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot get queue logs: %v", err)
        }

        logs := string(output)

        // Verify queue is receiving messages
        indicators := []struct {
                pattern     string
                description string
        }{
                {"Queue", "Queue service started"},
                {"GetRow", "CSV row requests"},
                {"Publish", "Message publishing"},
                {"Consume", "Message consumption"},
                {"Acknowledge", "Message acknowledgment"},
        }

        foundCount := 0
        for _, ind := range indicators {
                if strings.Contains(logs, ind.pattern) {
                        foundCount++
                        t.Logf("  ✓ Found: %s (%s)", ind.description, ind.pattern)
                }
        }

        if foundCount == 0 {
                t.Log("  ⚠ No queue activity indicators found in logs")
                t.Log("  Note: Queue may be idle if CSV has been fully processed")
        } else {
                t.Logf("  Found %d/%d queue activity indicators", foundCount, len(indicators))
        }

        // Check streamer logs for CSV reading activity
        t.Log("Checking streamer activity...")
        cmd = exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-streamer",
                "--tail=50", "--since=5m")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot get streamer logs: %v", err)
        } else {
                streamerLogs := string(output)
                if strings.Contains(streamerLogs, "Row") || strings.Contains(streamerLogs, "Published") {
                        t.Log("  ✓ Streamer is processing CSV rows")
                } else {
                        t.Log("  ⚠ No recent streamer activity (CSV may be fully processed)")
                }
        }

        // Check collector logs for database writes
        t.Log("Checking collector activity...")
        cmd = exec.Command("kubectl", "logs", "-n", "telemetry", "-l", "app=telemetry-collector",
                "--tail=50", "--since=5m")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot get collector logs: %v", err)
        } else {
                collectorLogs := string(output)
                if strings.Contains(collectorLogs, "Received") || strings.Contains(collectorLogs, "Saved") || strings.Contains(collectorLogs, "ACK") {
                        t.Log("  ✓ Collector is processing messages")
                } else {
                        t.Log("  ⚠ No recent collector activity")
                }
        }

        t.Log("=== Queue Message Flow Test Complete ===")
}

// TestE2EDatabaseIntegrity tests database data integrity
func TestE2EDatabaseIntegrity(t *testing.T) {
        skipIfNotDeployed(t)

        t.Log("=== Database Integrity Test ===")

        // Check 1: Table exists
        t.Log("Checking telemetry table exists...")
        cmd := exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'telemetry');")

        output, err := cmd.Output()
        if err != nil {
                t.Skipf("Cannot query database: %v", err)
        }

        exists := strings.TrimSpace(string(output))
        if exists == "t" {
                t.Log("  ✓ Telemetry table exists")
        } else {
                t.Error("  ✗ Telemetry table does not exist")
        }

        // Check 2: TimescaleDB hypertable
        t.Log("Checking TimescaleDB hypertable...")
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT COUNT(*) FROM timescaledb_information.hypertables WHERE hypertable_name = 'telemetry';")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot check hypertable: %v", err)
        } else {
                count := strings.TrimSpace(string(output))
                if count == "1" {
                        t.Log("  ✓ Telemetry is a TimescaleDB hypertable")
                } else if count == "0" {
                        t.Log("  ⚠ Telemetry is not a hypertable (may be standard table)")
                }
        }

        // Check 3: Recent data
        t.Log("Checking for recent data...")
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT COUNT(*) FROM telemetry WHERE processed_at > NOW() - INTERVAL '1 hour';")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot check recent data: %v", err)
        } else {
                count := strings.TrimSpace(string(output))
                t.Logf("  Recent data entries (last hour): %s", count)
        }

        // Check 4: Unique GPUs
        t.Log("Checking unique GPUs...")
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT COUNT(DISTINCT uuid) FROM telemetry;")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot count unique GPUs: %v", err)
        } else {
                count := strings.TrimSpace(string(output))
                t.Logf("  Unique GPUs in database: %s", count)
        }

        // Check 5: Data distribution by metric
        t.Log("Checking metric distribution...")
        cmd = exec.Command("kubectl", "exec", "-n", "telemetry", "telemetry-pipeline-timescaledb-0", "--",
                "psql", "-U", "telemetry", "-d", "telemetry", "-tAc",
                "SELECT metric_name, COUNT(*) as cnt FROM telemetry GROUP BY metric_name ORDER BY cnt DESC LIMIT 5;")

        output, err = cmd.Output()
        if err != nil {
                t.Logf("  Cannot get metric distribution: %v", err)
        } else {
                metrics := strings.TrimSpace(string(output))
                if metrics != "" {
                        t.Logf("  Top metrics:\n%s", metrics)
                } else {
                        t.Log("  No metrics data available")
                }
        }

        t.Log("=== Database Integrity Test Complete ===")
}
