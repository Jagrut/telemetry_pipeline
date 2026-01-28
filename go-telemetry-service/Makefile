.PHONY: all proto build test coverage run-queue run-streamer run-collector run-api docker-build docker-compose-up docker-compose-down clean help setup install-go install-tools kind-create kind-deploy kind-delete openapi install-swag

# Variables
GO_VERSION := 1.25.5

# OS Detection (darwin for macOS, linux for Linux)
OS := $(shell uname -s | tr '[:upper:]' '[:lower:]')
# Architecture normalization (arm64 for Apple Silicon/aarch64, amd64 for x86_64)
ARCH := $(shell uname -m | sed 's/aarch64/arm64/;s/x86_64/amd64/')

# Go download URL (uses OS and ARCH)
GO_TAR := go$(GO_VERSION).$(OS)-$(ARCH).tar.gz
GO_URL := https://go.dev/dl/$(GO_TAR)
GOPATH := $(HOME)/go
GOBIN := $(GOPATH)/bin
GO := $(shell which go 2>/dev/null || echo "/usr/local/go/bin/go")
PATH := $(PATH):/usr/local/go/bin:$(GOBIN)

# KIND and kubectl versions
KIND_VERSION := v0.24.0
KUBECTL_VERSION := v1.35.0

# Helm - Latest version
HELM_VERSION := v3.19.4
HELM := $(shell which helm 2>/dev/null || echo "$(GOBIN)/helm")

# Protoc - Latest version
PROTOC_VERSION := 33.3

PROTOC := protoc
DOCKER := docker
DOCKER_COMPOSE := docker-compose
KIND := $(GOBIN)/kind
KUBECTL := kubectl

# Directories
PROTO_DIR := pkg/proto
CMD_DIR := cmd
INTERNAL_DIR := internal
TEST_DIR := test

# Service binaries
BIN_QUEUE := bin/queue
BIN_STREAMER := bin/streamer
BIN_COLLECTOR := bin/collector
BIN_API := bin/api

# Docker image names
IMAGE_PREFIX := telemetry
VERSION := 1.0
KIND_CLUSTER_NAME := telemetry-cluster

all: setup proto build test

# ==============================================================================
# SETUP & INSTALLATION (OS-INDEPENDENT - Uses Pre-built Binaries)
# ==============================================================================

# Complete setup: installs everything needed (NO OS DEPENDENCY)
setup: install-go install-tools deps proto
	@echo "✅ Setup complete! You can now run: make helm-deploy"
	@echo "📝 Go version: $$($(GO) version)"
	@echo "📝 Helm version: $$($(HELM) version --short)"
	@echo "📝 KIND version: $$($(KIND) version)"
	@echo "📝 kubectl version: $$(kubectl version --client --short 2>/dev/null || echo 'installed')"

# Check system requirements (minimal - just curl and tar)
check-system:
	@echo "🔍 Checking system requirements..."
	@# Check for Windows (native or MINGW/MSYS/Cygwin)
	@OS_CHECK=$$(uname -s); \
	case "$$OS_CHECK" in \
		MINGW*|MSYS*|CYGWIN*) \
			echo "❌ Windows detected ($$OS_CHECK)"; \
			echo ""; \
			echo "   This Makefile requires Unix shell commands and is not compatible"; \
			echo "   with native Windows. Please use one of these options:"; \
			echo ""; \
			echo "   1. WSL (Recommended): Install Windows Subsystem for Linux"; \
			echo "      https://docs.microsoft.com/en-us/windows/wsl/install"; \
			echo ""; \
			echo "   2. Docker Desktop with WSL 2 backend"; \
			echo "      https://docs.docker.com/desktop/windows/wsl/"; \
			echo ""; \
			exit 1; \
			;; \
		*) \
			echo "✅ OS: $$OS_CHECK (supported)"; \
			;; \
	esac
	@command -v curl >/dev/null 2>&1 || (echo "❌ curl not found. Please install curl first" && exit 1)
	@command -v tar >/dev/null 2>&1 || (echo "❌ tar not found. Please install tar first" && exit 1)
	@command -v unzip >/dev/null 2>&1 || (echo "❌ unzip not found. Please install unzip first" && exit 1)
	@command -v make >/dev/null 2>&1 || (echo "❌ make not found. Please install make first" && exit 1)
	@command -v docker >/dev/null 2>&1 || (echo "❌ docker not found. Please install docker first (see: https://docs.docker.com/engine/install/)" && exit 1)
	@echo "✅ System requirements satisfied (curl, tar, unzip, make, docker)"

# Install Go if not present or version mismatch (OS-independent)
install-go: check-system
	@echo "🔍 Checking Go installation..."
	@if [ ! -f /usr/local/go/bin/go ]; then \
		echo "📦 Installing Go $(GO_VERSION)..."; \
		cd /tmp && \
		if ! curl -fSL --retry 3 --retry-delay 2 -o $(GO_TAR) $(GO_URL); then \
			echo "❌ Failed to download Go from $(GO_URL)"; \
			echo "   Please check your internet connection and DNS resolution"; \
			exit 1; \
		fi && \
		if [ "$$(id -u)" = "0" ]; then rm -rf /usr/local/go; else sudo rm -rf /usr/local/go; fi && \
		if [ "$$(id -u)" = "0" ]; then tar -C /usr/local -xzf $(GO_TAR); else sudo tar -C /usr/local -xzf $(GO_TAR); fi && \
		rm $(GO_TAR); \
		echo "✅ Go $(GO_VERSION) installed successfully"; \
	else \
		INSTALLED_VERSION=$$($(GO) version | awk '{print $$3}' | sed 's/go//'); \
		REQUIRED_MAJOR=$$(echo $(GO_VERSION) | cut -d. -f1); \
		REQUIRED_MINOR=$$(echo $(GO_VERSION) | cut -d. -f2); \
		INSTALLED_MAJOR=$$(echo $$INSTALLED_VERSION | cut -d. -f1); \
		INSTALLED_MINOR=$$(echo $$INSTALLED_VERSION | cut -d. -f2); \
		if [ "$$INSTALLED_MAJOR" -lt "$$REQUIRED_MAJOR" ] || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -lt "$$REQUIRED_MINOR" ]); then \
			echo "⚠️  Go version outdated. Installed: $$INSTALLED_VERSION, Required: $(GO_VERSION)"; \
			echo "📦 Updating Go to $(GO_VERSION)..."; \
			cd /tmp && \
			if ! curl -fSL --retry 3 --retry-delay 2 -o $(GO_TAR) $(GO_URL); then \
				echo "❌ Failed to download Go from $(GO_URL)"; \
				echo "   Please check your internet connection and DNS resolution"; \
				exit 1; \
			fi && \
			if [ "$$(id -u)" = "0" ]; then rm -rf /usr/local/go; else sudo rm -rf /usr/local/go; fi && \
			if [ "$$(id -u)" = "0" ]; then tar -C /usr/local -xzf $(GO_TAR); else sudo tar -C /usr/local -xzf $(GO_TAR); fi && \
			rm $(GO_TAR); \
			echo "✅ Go $(GO_VERSION) installed successfully"; \
		else \
			echo "✅ Go $$INSTALLED_VERSION already installed (>= $(GO_VERSION))"; \
		fi \
	fi
	@mkdir -p $(GOPATH)/bin
	@echo 'export PATH=$$PATH:/usr/local/go/bin:$(GOBIN)' >> $(HOME)/.bashrc 2>/dev/null || true

# Install all required tools (OS-independent binaries)
install-tools: install-protoc install-proto-plugins install-kind install-kubectl install-helm
	@echo "✅ All tools installed"

# Install protoc compiler (pre-built binary) - with version check
install-protoc:
	@echo "🔍 Checking protoc installation..."
	@INSTALL_PROTOC=0; \
	if ! command -v protoc >/dev/null 2>&1; then \
		echo "📦 protoc not found, installing..."; \
		INSTALL_PROTOC=1; \
	else \
		INSTALLED_VERSION=$$(protoc --version | grep -oE '[0-9]+\.[0-9]+' | head -1); \
		REQUIRED_VERSION=$(PROTOC_VERSION); \
		INSTALLED_MAJOR=$$(echo $$INSTALLED_VERSION | cut -d. -f1); \
		INSTALLED_MINOR=$$(echo $$INSTALLED_VERSION | cut -d. -f2); \
		REQUIRED_MAJOR=$$(echo $$REQUIRED_VERSION | cut -d. -f1); \
		REQUIRED_MINOR=$$(echo $$REQUIRED_VERSION | cut -d. -f2); \
		if [ "$$INSTALLED_MAJOR" -lt "$$REQUIRED_MAJOR" ] || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -lt "$$REQUIRED_MINOR" ]); then \
			echo "⚠️  protoc version outdated. Installed: $$INSTALLED_VERSION, Required: $(PROTOC_VERSION)"; \
			echo "🗑️  Removing old protoc..."; \
			if [ "$$(id -u)" = "0" ]; then rm -f /usr/local/bin/protoc; else sudo rm -f /usr/local/bin/protoc; fi; \
			INSTALL_PROTOC=1; \
		else \
			echo "✅ protoc $$INSTALLED_VERSION already installed (>= $(PROTOC_VERSION))"; \
		fi \
	fi; \
	if [ "$$INSTALL_PROTOC" = "1" ]; then \
		echo "📦 Installing protoc v$(PROTOC_VERSION) (pre-built binary)..."; \
		ARCH=$$(uname -m | sed 's/aarch64/aarch_64/;s/x86_64/x86_64/'); \
		PROTOC_OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
		if [ "$$PROTOC_OS" = "darwin" ]; then \
			PROTOC_OS="osx"; \
			if [ "$$ARCH" = "aarch_64" ]; then ARCH="aarch_64"; fi; \
		fi; \
		PROTOC_ZIP="protoc-$(PROTOC_VERSION)-$$PROTOC_OS-$$ARCH.zip"; \
		PROTOC_URL="https://github.com/protocolbuffers/protobuf/releases/download/v$(PROTOC_VERSION)/$$PROTOC_ZIP"; \
		cd /tmp && \
		if ! curl -fSL --retry 3 --retry-delay 2 -o "$$PROTOC_ZIP" "$$PROTOC_URL"; then \
			echo "❌ Failed to download protoc from $$PROTOC_URL"; \
			echo "   Please check your internet connection and DNS resolution for github.com"; \
			exit 1; \
		fi && \
		unzip -oq "$$PROTOC_ZIP" -d protoc && \
		if [ "$$(id -u)" = "0" ]; then \
			cp protoc/bin/protoc /usr/local/bin/ && chmod a+rx /usr/local/bin/protoc; \
		else \
			sudo cp protoc/bin/protoc /usr/local/bin/ && sudo chmod a+rx /usr/local/bin/protoc; \
		fi && \
		rm -rf protoc "$$PROTOC_ZIP"; \
		echo "✅ protoc v$(PROTOC_VERSION) installed"; \
	fi

# Install protoc Go plugins
install-proto-plugins:
	@echo "🔍 Checking protoc-gen-go plugins..."
	@export PATH=/usr/local/go/bin:$(GOBIN):$$PATH && \
	if [ ! -f $(GOBIN)/protoc-gen-go ]; then \
		echo "📦 Installing protoc-gen-go..."; \
		$(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@latest; \
		echo "✅ protoc-gen-go installed"; \
	else \
		echo "✅ protoc-gen-go already installed"; \
	fi
	@export PATH=/usr/local/go/bin:$(GOBIN):$$PATH && \
	if [ ! -f $(GOBIN)/protoc-gen-go-grpc ]; then \
		echo "📦 Installing protoc-gen-go-grpc..."; \
		$(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest; \
		echo "✅ protoc-gen-go-grpc installed"; \
	else \
		echo "✅ protoc-gen-go-grpc already installed"; \
	fi

# Install KIND (Kubernetes in Docker) - pre-built binary with version check
install-kind:
	@echo "🔍 Checking KIND installation..."
	@INSTALL_KIND=0; \
	if [ ! -f $(GOBIN)/kind ] && ! command -v kind >/dev/null 2>&1; then \
		echo "📦 KIND not found, installing..."; \
		INSTALL_KIND=1; \
	else \
		KIND_BIN=$$(command -v kind 2>/dev/null || echo "$(GOBIN)/kind"); \
		INSTALLED_VERSION=$$($$KIND_BIN version | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+' | head -1); \
		REQUIRED_VERSION=$(KIND_VERSION); \
		INSTALLED_MAJOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f1); \
		INSTALLED_MINOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f2); \
		INSTALLED_PATCH=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f3); \
		REQUIRED_MAJOR=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f1); \
		REQUIRED_MINOR=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f2); \
		REQUIRED_PATCH=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f3); \
		if [ "$$INSTALLED_MAJOR" -lt "$$REQUIRED_MAJOR" ] || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -lt "$$REQUIRED_MINOR" ]) || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -eq "$$REQUIRED_MINOR" ] && [ "$$INSTALLED_PATCH" -lt "$$REQUIRED_PATCH" ]); then \
			echo "⚠️  KIND version outdated. Installed: $$INSTALLED_VERSION, Required: $(KIND_VERSION)"; \
			echo "🗑️  Removing old KIND..."; \
			rm -f $(GOBIN)/kind; \
			if [ "$$(id -u)" = "0" ]; then rm -f /usr/local/bin/kind 2>/dev/null || true; else sudo rm -f /usr/local/bin/kind 2>/dev/null || true; fi; \
			INSTALL_KIND=1; \
		else \
			echo "✅ KIND $$INSTALLED_VERSION already installed (>= $(KIND_VERSION))"; \
		fi \
	fi; \
	if [ "$$INSTALL_KIND" = "1" ]; then \
		echo "📦 Installing KIND $(KIND_VERSION) (pre-built binary)..."; \
		ARCH=$$(uname -m | sed 's/aarch64/arm64/;s/x86_64/amd64/'); \
		KIND_OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
		KIND_URL="https://kind.sigs.k8s.io/dl/$(KIND_VERSION)/kind-$$KIND_OS-$$ARCH"; \
		if ! curl -fSL --retry 3 --retry-delay 2 -o $(GOBIN)/kind "$$KIND_URL"; then \
			echo "❌ Failed to download KIND from $$KIND_URL"; \
			echo "   Please check your internet connection and DNS resolution for kind.sigs.k8s.io"; \
			exit 1; \
		fi && \
		chmod +x $(GOBIN)/kind; \
		echo "✅ KIND $(KIND_VERSION) installed at $(GOBIN)/kind"; \
	fi

# Install kubectl - pre-built binary with version check (pinned to KUBECTL_VERSION)
install-kubectl:
	@echo "🔍 Checking kubectl installation..."
	@INSTALL_KUBECTL=0; \
	TARGET_VERSION=$(KUBECTL_VERSION); \
	if ! command -v kubectl >/dev/null 2>&1; then \
		echo "📦 kubectl not found, installing..."; \
		INSTALL_KUBECTL=1; \
	else \
		INSTALLED_VERSION=$$(kubectl version --client -o json 2>/dev/null | grep -oE '"gitVersion":\s*"v[0-9]+\.[0-9]+\.[0-9]+"' | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+' || echo "v0.0.0"); \
		INSTALLED_MAJOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f1); \
		INSTALLED_MINOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f2); \
		TARGET_MAJOR=$$(echo $$TARGET_VERSION | sed 's/v//' | cut -d. -f1); \
		TARGET_MINOR=$$(echo $$TARGET_VERSION | sed 's/v//' | cut -d. -f2); \
		if [ "$$INSTALLED_MAJOR" -lt "$$TARGET_MAJOR" ] || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$TARGET_MAJOR" ] && [ "$$INSTALLED_MINOR" -lt "$$TARGET_MINOR" ]); then \
			echo "⚠️  kubectl version outdated. Installed: $$INSTALLED_VERSION, Required: $$TARGET_VERSION"; \
			echo "🗑️  Removing old kubectl..."; \
			if [ "$$(id -u)" = "0" ]; then rm -f /usr/local/bin/kubectl; else sudo rm -f /usr/local/bin/kubectl; fi; \
			INSTALL_KUBECTL=1; \
		else \
			echo "✅ kubectl $$INSTALLED_VERSION already installed (>= $$TARGET_VERSION)"; \
		fi \
	fi; \
	if [ "$$INSTALL_KUBECTL" = "1" ]; then \
		echo "📦 Installing kubectl $$TARGET_VERSION (pre-built binary)..."; \
		ARCH=$$(uname -m | sed 's/aarch64/arm64/;s/x86_64/amd64/'); \
		KUBECTL_OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
		KUBECTL_URL="https://dl.k8s.io/release/$$TARGET_VERSION/bin/$$KUBECTL_OS/$$ARCH/kubectl"; \
		if ! curl -fSL --retry 3 --retry-delay 2 -o /tmp/kubectl "$$KUBECTL_URL"; then \
			echo "❌ Failed to download kubectl from $$KUBECTL_URL"; \
			echo "   Please check your internet connection and DNS resolution for dl.k8s.io"; \
			exit 1; \
		fi && \
		chmod +x /tmp/kubectl && \
		if [ "$$(id -u)" = "0" ]; then \
			install -m 0755 /tmp/kubectl /usr/local/bin/kubectl; \
		else \
			if [ "$$(uname -s)" = "Darwin" ]; then \
				sudo install -m 0755 /tmp/kubectl /usr/local/bin/kubectl; \
			else \
				sudo install -o root -g root -m 0755 /tmp/kubectl /usr/local/bin/kubectl; \
			fi; \
		fi && \
		rm /tmp/kubectl; \
		echo "✅ kubectl $$TARGET_VERSION installed"; \
	fi

# Install Helm - pre-built binary with version check
install-helm:
	@echo "🔍 Checking Helm installation..."
	@INSTALL_HELM=0; \
	if ! command -v helm >/dev/null 2>&1 && [ ! -f $(GOBIN)/helm ]; then \
		echo "📦 Helm not found, installing..."; \
		INSTALL_HELM=1; \
	else \
		HELM_BIN=$$(command -v helm 2>/dev/null || echo "$(GOBIN)/helm"); \
		INSTALLED_VERSION=$$($$HELM_BIN version --short 2>/dev/null | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+' | head -1); \
		REQUIRED_VERSION=$(HELM_VERSION); \
		INSTALLED_MAJOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f1); \
		INSTALLED_MINOR=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f2); \
		INSTALLED_PATCH=$$(echo $$INSTALLED_VERSION | sed 's/v//' | cut -d. -f3); \
		REQUIRED_MAJOR=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f1); \
		REQUIRED_MINOR=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f2); \
		REQUIRED_PATCH=$$(echo $$REQUIRED_VERSION | sed 's/v//' | cut -d. -f3); \
		if [ "$$INSTALLED_MAJOR" -lt "$$REQUIRED_MAJOR" ] || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -lt "$$REQUIRED_MINOR" ]) || \
		   ([ "$$INSTALLED_MAJOR" -eq "$$REQUIRED_MAJOR" ] && [ "$$INSTALLED_MINOR" -eq "$$REQUIRED_MINOR" ] && [ "$$INSTALLED_PATCH" -lt "$$REQUIRED_PATCH" ]); then \
			echo "⚠️  Helm version outdated. Installed: $$INSTALLED_VERSION, Required: $(HELM_VERSION)"; \
			echo "🗑️  Removing old Helm..."; \
			rm -f $(GOBIN)/helm; \
			if [ "$$(id -u)" = "0" ]; then rm -f /usr/local/bin/helm 2>/dev/null || true; else sudo rm -f /usr/local/bin/helm 2>/dev/null || true; fi; \
			INSTALL_HELM=1; \
		else \
			echo "✅ Helm $$INSTALLED_VERSION already installed (>= $(HELM_VERSION))"; \
		fi \
	fi; \
	if [ "$$INSTALL_HELM" = "1" ]; then \
		echo "📦 Installing Helm $(HELM_VERSION) (pre-built binary)..."; \
		ARCH=$$(uname -m | sed 's/aarch64/arm64/;s/x86_64/amd64/'); \
		HELM_OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
		HELM_TAR="helm-$(HELM_VERSION)-$$HELM_OS-$$ARCH.tar.gz"; \
		HELM_URL="https://get.helm.sh/$$HELM_TAR"; \
		cd /tmp && \
		if ! curl -fSL --retry 3 --retry-delay 2 -o "$$HELM_TAR" "$$HELM_URL"; then \
			echo "❌ Failed to download Helm from $$HELM_URL"; \
			echo "   Please check your internet connection and DNS resolution for get.helm.sh"; \
			exit 1; \
		fi && \
		tar -xzf "$$HELM_TAR" && \
		mv "$$HELM_OS-$$ARCH/helm" $(GOBIN)/helm && \
		chmod +x $(GOBIN)/helm && \
		rm -rf "$$HELM_OS-$$ARCH" "$$HELM_TAR"; \
		echo "✅ Helm $(HELM_VERSION) installed at $(GOBIN)/helm"; \
	fi

# ==============================================================================
# PROTOBUF GENERATION
# ==============================================================================

# Generate protobuf code
proto:
	@echo "🔧 Generating protobuf code..."
	@mkdir -p $(PROTO_DIR)
	@export PATH=/usr/local/go/bin:$(GOBIN):/usr/local/bin:$$PATH && \
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto
	@echo "✅ Protobuf code generated successfully"

# ==============================================================================
# DEPENDENCIES
# ==============================================================================

# Install dependencies
deps:
	@echo "📦 Installing Go dependencies..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) mod download && \
	$(GO) mod tidy
	@echo "✅ Dependencies installed"

# ==============================================================================
# BUILD
# ==============================================================================

# Build all services
build: proto
	@echo "🔨 Building services..."
	@mkdir -p bin
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) build -o $(BIN_QUEUE) $(CMD_DIR)/queue/main.go && \
	$(GO) build -o $(BIN_STREAMER) $(CMD_DIR)/streamer/main.go && \
	$(GO) build -o $(BIN_COLLECTOR) $(CMD_DIR)/collector/main.go && \
	$(GO) build -o $(BIN_API) $(CMD_DIR)/api/main.go
	@echo "✅ Build completed successfully"

# Build specific services
build-queue: proto
	@export PATH=/usr/local/go/bin:$$PATH && $(GO) build -o $(BIN_QUEUE) $(CMD_DIR)/queue/main.go

build-streamer: proto
	@export PATH=/usr/local/go/bin:$$PATH && $(GO) build -o $(BIN_STREAMER) $(CMD_DIR)/streamer/main.go

build-collector: proto
	@export PATH=/usr/local/go/bin:$$PATH && $(GO) build -o $(BIN_COLLECTOR) $(CMD_DIR)/collector/main.go

build-api: proto
	@export PATH=/usr/local/go/bin:$$PATH && $(GO) build -o $(BIN_API) $(CMD_DIR)/api/main.go

# ==============================================================================
# TESTING
# ==============================================================================

# Run unit tests
test:
	@echo "🧪 Running unit tests..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) test -v -timeout 60s ./$(TEST_DIR)/api/... ./$(TEST_DIR)/config/... ./$(TEST_DIR)/csv/... ./$(TEST_DIR)/models/... ./$(TEST_DIR)/queue/... ./$(TEST_DIR)/storage/...
	@echo "✅ Unit tests completed"

# Run unit tests in short mode (skip long-running tests)
test-short:
	@echo "🧪 Running unit tests (short mode)..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) test -v -short -timeout 60s ./$(TEST_DIR)/api/... ./$(TEST_DIR)/config/... ./$(TEST_DIR)/csv/... ./$(TEST_DIR)/models/... ./$(TEST_DIR)/queue/... ./$(TEST_DIR)/storage/...
	@echo "✅ Unit tests completed"

# Run system tests (requires deployed cluster)
test-system:
	@echo "🧪 Running system tests..."
	@echo "   Prerequisites: KIND cluster with telemetry-pipeline deployed"
	@echo "   API URL: $${TELEMETRY_API_URL:-http://127.0.0.1:8080}"
	@echo ""
	@echo "   To override API URL: TELEMETRY_API_URL=http://your-host:8080 make test-system"
	@echo ""
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) test -v -timeout 5m ./test/system/...
	@echo "✅ System tests completed"

# Run all tests (unit + system)
test-all: test test-system
	@echo "✅ All tests completed"

# Run failover test (simulates primary failure)
test-failover:
	@echo "🧪 Running PostgreSQL HA failover test..."
	@echo "   This test will DELETE the primary database pod!"
	@echo ""
	@./scripts/test-failover.sh

# Run tests with coverage
coverage:
	@echo "📊 Running tests with coverage..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) test -v -coverprofile=coverage.out -covermode=atomic \
		-coverpkg=./$(INTERNAL_DIR)/... ./$(TEST_DIR)/... && \
	$(GO) tool cover -html=coverage.out -o coverage.html && \
	$(GO) tool cover -func=coverage.out | grep total | awk '{print "📈 Total Coverage: " $$3}'
	@echo "✅ Coverage report generated: coverage.html"

# ==============================================================================
# RUN LOCALLY
# ==============================================================================

# Run services locally
run-queue: build-queue
	@echo "🚀 Starting Queue Service..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	QUEUE_ADDR=:50051 CSV_FILE_PATH=data/dcgm_metrics.csv $(BIN_QUEUE)

run-streamer: build-streamer
	@echo "🚀 Starting Streamer..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	QUEUE_ADDR=localhost:50051 CSV_FILE_PATH=data/dcgm_metrics.csv PROCESS_INTERVAL=5s $(BIN_STREAMER)

run-collector: build-collector
	@echo "🚀 Starting Collector..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	QUEUE_ADDR=localhost:50051 DATABASE_URL="postgres://telemetry:telemetry@localhost:5432/telemetry?sslmode=disable" $(BIN_COLLECTOR)

run-api: build-api
	@echo "🚀 Starting API Gateway..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	API_ADDR=:8080 DATABASE_URL="postgres://telemetry:telemetry@localhost:5432/telemetry?sslmode=disable" $(BIN_API)

# ==============================================================================
# HELM DEPLOYMENT (PRIMARY METHOD)
# ==============================================================================

# Deploy using Helm (Patroni HA - default)
helm-deploy: kind-load-images
	@echo "🚀 Deploying with Patroni (production-grade HA)..."
	@kubectl create namespace telemetry --dry-run=client -o yaml | kubectl apply -f -
	@echo "📦 Installing with Patroni configuration..."
	@$(HELM) upgrade --install telemetry-pipeline deployments/helm/telemetry-pipeline \
		--namespace telemetry \
		--set timescaledb.patroni.enabled=true \
		--set timescaledb.failover.enabled=false \
		--set timescaledb.replicas=3 \
		--set streamer.replicas=2 \
		--set collector.replicas=2 \
		--create-namespace
	@echo ""
	@echo "⏳ Waiting for all TimescaleDB pods (3 replicas)..."
	@counter=0; \
	while [ $$counter -lt 600 ]; do \
		ready=$$(kubectl get pods -n telemetry -l app=timescaledb --no-headers 2>/dev/null | grep -c "1/1.*Running" || echo "0"); \
		total=3; \
		echo "   TimescaleDB: $$ready/$$total pods ready ($$counter/600 seconds)"; \
		if [ "$$ready" -eq "$$total" ]; then \
			echo "   ✅ All TimescaleDB pods running!"; \
			break; \
		fi; \
		sleep 30; \
		counter=$$((counter + 30)); \
	done
	@echo ""
	@echo "⏳ Waiting for all deployments to be ready..."
	@for dep in telemetry-api telemetry-queue telemetry-streamer telemetry-collector; do \
		echo "   Waiting for $$dep..."; \
		kubectl rollout status deployment/$$dep -n telemetry --timeout=120s 2>/dev/null || echo "   ⚠️  $$dep not ready yet"; \
	done
	@echo ""
	@echo "🔍 Final Status Check:"
	@echo ""
	@echo "📊 TimescaleDB Pods:"
	@kubectl get pods -n telemetry -l app=timescaledb -o wide
	@echo ""
	@echo "🚀 Deployments:"
	@kubectl get deployments -n telemetry -o wide
	@echo ""
	@echo "✅ Patroni deployment complete!"
	@echo ""
	@echo "📝 Useful commands:"
	@echo "  make patroni-status     - Check Patroni cluster status"
	@echo "  make cluster-health     - Full cluster health check"
	@echo "  make patroni-switchover - Perform planned failover"
	@echo "  make helm-scale-streamer REPLICAS=5 - Scale streamer"
	@echo "  make helm-scale-collector MIN=3 MAX=10 - Update collector HPA"
	@echo "  - View HPA status: kubectl get hpa -n telemetry"

# Alias: helm-deploy-patroni -> helm-deploy (Patroni is the default and only deployment)
helm-deploy-patroni: helm-deploy

# Scale streamers using Helm
helm-scale-streamer:
	@if [ -z "$(REPLICAS)" ]; then \
		read -p "Enter number of streamer replicas: " replicas; \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set streamer.replicas=$$replicas; \
	else \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set streamer.replicas=$(REPLICAS); \
	fi
	@echo "✅ Streamers scaled"

# Note: Collectors use HPA, so manual scaling affects HPA min/max
helm-scale-collector:
	@if [ -z "$(MIN)" ] || [ -z "$(MAX)" ]; then \
		read -p "Enter minimum collector replicas: " minrep; \
		read -p "Enter maximum collector replicas (up to 10): " maxrep; \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.autoscaling.minReplicas=$$minrep \
			--set collector.autoscaling.maxReplicas=$$maxrep; \
	else \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.autoscaling.minReplicas=$(MIN) \
			--set collector.autoscaling.maxReplicas=$(MAX); \
	fi
	@echo "✅ Collector HPA updated"

# Force exact collector replica count (sets HPA min=max=REPLICAS)
# Usage: make collector-force-replicas REPLICAS=10
collector-force-replicas:
	@if [ -z "$(REPLICAS)" ]; then \
		read -p "Enter exact number of collector replicas (1-10): " replicas; \
		if [ "$$replicas" -lt 1 ] || [ "$$replicas" -gt 10 ]; then \
			echo "❌ Invalid replica count. Must be between 1 and 10."; \
			exit 1; \
		fi; \
		echo "🔧 Forcing collector replicas to $$replicas (HPA min=max=$$replicas)..."; \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.autoscaling.minReplicas=$$replicas \
			--set collector.autoscaling.maxReplicas=$$replicas; \
	else \
		if [ "$(REPLICAS)" -lt 1 ] || [ "$(REPLICAS)" -gt 10 ]; then \
			echo "❌ Invalid replica count. Must be between 1 and 10."; \
			exit 1; \
		fi; \
		echo "🔧 Forcing collector replicas to $(REPLICAS) (HPA min=max=$(REPLICAS))..."; \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.autoscaling.minReplicas=$(REPLICAS) \
			--set collector.autoscaling.maxReplicas=$(REPLICAS); \
	fi
	@echo "⏳ Waiting for collector deployment to scale..."
	@kubectl rollout status deployment/telemetry-collector -n telemetry --timeout=120s
	@echo ""
	@echo "✅ Collector scaled to exact replica count"
	@echo "📊 Current status:"
	@kubectl get deployment telemetry-collector -n telemetry
	@kubectl get hpa telemetry-collector-hpa -n telemetry

# Scale collector without HPA (disables HPA temporarily)
# Usage: make collector-scale-no-hpa REPLICAS=10
collector-scale-no-hpa:
	@if [ -z "$(REPLICAS)" ]; then \
		read -p "Enter number of collector replicas (1-10): " replicas; \
	else \
		replicas=$(REPLICAS); \
	fi; \
	if [ "$$replicas" -lt 1 ] || [ "$$replicas" -gt 10 ]; then \
		echo "❌ Invalid replica count. Must be between 1 and 10."; \
		exit 1; \
	fi; \
	echo "🔧 Disabling HPA and scaling collectors to $$replicas..."; \
	echo "⚠️  Note: HPA will be paused. Run 'make collector-enable-hpa' to re-enable."; \
	kubectl annotate hpa telemetry-collector-hpa -n telemetry autoscaling.kubernetes.io/paused=true --overwrite 2>/dev/null || true; \
	kubectl scale deployment/telemetry-collector -n telemetry --replicas=$$replicas; \
	echo "⏳ Waiting for deployment to scale..."; \
	kubectl rollout status deployment/telemetry-collector -n telemetry --timeout=120s; \
	echo ""; \
	echo "✅ Collector scaled to $$replicas replicas (HPA paused)"; \
	kubectl get deployment telemetry-collector -n telemetry

# Re-enable HPA for collectors after manual scaling
collector-enable-hpa:
	@echo "🔧 Re-enabling HPA for collectors..."
	@kubectl annotate hpa telemetry-collector-hpa -n telemetry autoscaling.kubernetes.io/paused- --overwrite 2>/dev/null || true
	@echo "✅ HPA re-enabled"
	@echo "📊 HPA status:"
	@kubectl get hpa telemetry-collector-hpa -n telemetry

# Quick scale: Scale collectors to 10 replicas immediately
collector-scale-max:
	@echo "🚀 Scaling collectors to maximum (10 replicas)..."
	@$(MAKE) --no-print-directory collector-force-replicas REPLICAS=10

# Configure collector batch size for stress testing
helm-set-batch-size:
	@if [ -z "$(BATCH_SIZE)" ]; then \
		read -p "Enter collector batch size (default: 10, stress test: 100-500): " batchsize; \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.config.batchSize=$$batchsize; \
	else \
		$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
			--namespace telemetry \
			--reuse-values \
			--set collector.config.batchSize=$(BATCH_SIZE); \
	fi
	@echo "✅ Collector batch size updated"
	@echo "📝 Restart collectors to apply: kubectl rollout restart deployment/telemetry-collector -n telemetry"

# Stress test configuration - high throughput settings
helm-stress-test:
	@echo "🔥 Applying stress test configuration..."
	@$(HELM) upgrade telemetry-pipeline deployments/helm/telemetry-pipeline \
		--namespace telemetry \
		--reuse-values \
		--set streamer.replicas=5 \
		--set collector.config.batchSize=100 \
		--set collector.autoscaling.minReplicas=3 \
		--set collector.autoscaling.maxReplicas=10 \
		--set streamer.config.processInterval=1s
	@echo "✅ Stress test configuration applied"
	@echo "📝 Monitor with: kubectl get pods -n telemetry -w"

# Check Patroni cluster status
patroni-status:
	@echo "🔍 Patroni Cluster Status"
	@echo "========================="
	@echo ""
	@echo "📊 StatefulSet Status:"
	@kubectl get statefulset -n telemetry -l app=timescaledb -o wide
	@echo ""
	@echo "🐘 TimescaleDB Pods:"
	@kubectl get pods -n telemetry -l app=timescaledb -o wide
	@echo ""
	@echo "🔄 Checking each pod's role..."
	@for i in 0 1 2; do \
		pod="telemetry-pipeline-timescaledb-$$i"; \
		if kubectl get pod -n telemetry $$pod &> /dev/null; then \
			ready=$$(kubectl get pod -n telemetry $$pod -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || echo "Unknown"); \
			if [ "$$ready" = "True" ]; then \
				role=$$(kubectl exec -n telemetry $$pod -- curl -s localhost:8008/patroni 2>/dev/null | grep -o '"role":"[^"]*"' | cut -d'"' -f4 || echo "unknown"); \
				state=$$(kubectl exec -n telemetry $$pod -- curl -s localhost:8008/patroni 2>/dev/null | grep -o '"state":"[^"]*"' | cut -d'"' -f4 || echo "unknown"); \
				echo "  $$pod: role=$$role, state=$$state, ready=$$ready"; \
			else \
				echo "  $$pod: NOT READY (ready=$$ready)"; \
			fi; \
		else \
			echo "  $$pod: NOT FOUND"; \
		fi; \
	done
	@echo ""
	@echo "🎯 Primary Service Endpoint:"
	@kubectl get endpoints telemetry-pipeline-timescaledb -n telemetry -o jsonpath='{.subsets[0].addresses[*].ip}' 2>/dev/null && echo "" || echo "  No endpoints"
	@echo ""
	@echo "📖 Cluster info from Patroni REST API:"
	@kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- curl -s localhost:8008/cluster 2>/dev/null | python3 -m json.tool 2>/dev/null || echo "  (Patroni API not available)"

# Check all deployments status
deployment-status:
	@echo "🚀 Deployment Status"
	@echo "===================="
	@echo ""
	@echo "📦 All Deployments:"
	@kubectl get deployments -n telemetry -o wide
	@echo ""
	@echo "🔍 Checking each deployment..."
	@for dep in telemetry-api telemetry-queue telemetry-streamer telemetry-collector; do \
		if kubectl get deployment -n telemetry $$dep &> /dev/null; then \
			ready=$$(kubectl get deployment -n telemetry $$dep -o jsonpath='{.status.readyReplicas}' 2>/dev/null || echo "0"); \
			desired=$$(kubectl get deployment -n telemetry $$dep -o jsonpath='{.spec.replicas}' 2>/dev/null || echo "0"); \
			if [ "$$ready" = "$$desired" ] && [ "$$ready" != "0" ]; then \
				echo "  ✅ $$dep: $$ready/$$desired ready"; \
			else \
				echo "  ❌ $$dep: $$ready/$$desired ready"; \
			fi; \
		else \
			echo "  ⚠️  $$dep: NOT FOUND"; \
		fi; \
	done
	@echo ""
	@echo "📊 All Pods:"
	@kubectl get pods -n telemetry -o wide

# Full cluster health check
cluster-health:
	@echo "🏥 Full Cluster Health Check"
	@echo "============================="
	@echo ""
	@$(MAKE) --no-print-directory deployment-status
	@echo ""
	@$(MAKE) --no-print-directory patroni-status
	@echo ""
	@echo "🌐 Services:"
	@kubectl get svc -n telemetry
	@echo ""
	@echo "💾 Persistent Volume Claims:"
	@kubectl get pvc -n telemetry
	@echo ""
	@echo "🔗 API Health Check:"
	@curl -s http://localhost:8080/health 2>/dev/null && echo "" || echo "  API not accessible (port-forward may be needed)"

# Perform Patroni switchover (planned failover)
patroni-switchover:
	@echo "🔄 Initiating Patroni switchover..."
	@echo "This will gracefully transfer leadership to another node."
	@echo ""
	@echo "Current cluster state:"
	@kubectl exec -n telemetry telemetry-pipeline-timescaledb-0 -- patronictl list 2>/dev/null || echo "  (Could not get cluster state)"
	@echo ""
	@echo "Starting switchover..."
	@kubectl exec -it -n telemetry telemetry-pipeline-timescaledb-0 -- patronictl switchover --force

# Uninstall Helm release
helm-undeploy:
	@echo "🗑️  Uninstalling Helm release from KIND cluster..."
	@$(HELM) uninstall telemetry-pipeline -n telemetry || true
	@kubectl delete namespace telemetry --ignore-not-found=true
	@echo "✅ Helm release uninstalled"

# Show Helm release info
helm-status:
	@$(HELM) status telemetry-pipeline -n telemetry
	@echo ""
	@echo "Pods:"
	@kubectl get pods -n telemetry
	@echo ""
	@echo "HPA:"
	@kubectl get hpa -n telemetry
	@echo ""
	@echo "Services:"
	@kubectl get svc -n telemetry

# ==============================================================================
# KIND CLUSTER OPERATIONS
# ==============================================================================

# Create KIND cluster (1 control-plane + 3 workers) with retry logic
kind-create:
	@echo "🎯 Creating KIND cluster: $(KIND_CLUSTER_NAME) (1 control-plane + 3 workers)..."
	@mkdir -p $(HOME)/.kube
	@USE_SUDO=0; \
	if ! docker ps >/dev/null 2>&1; then \
		echo "⚠️  Docker requires elevated permissions. Will use sudo for KIND commands."; \
		USE_SUDO=1; \
	fi; \
	MAX_RETRIES=3; \
	RETRY_COUNT=0; \
	SUCCESS=0; \
	while [ $$RETRY_COUNT -lt $$MAX_RETRIES ]; do \
		RETRY_COUNT=$$((RETRY_COUNT + 1)); \
		echo "📍 Attempt $$RETRY_COUNT of $$MAX_RETRIES..."; \
		if [ "$$USE_SUDO" = "1" ]; then \
			sudo $(KIND) delete cluster --name $(KIND_CLUSTER_NAME) 2>/dev/null || true; \
			sleep 5; \
			if sudo $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config.yaml --wait 5m; then \
				echo "✅ KIND cluster created successfully (1 control-plane + 3 workers)"; \
				echo "🔧 Setting kubectl context for current user..."; \
				sudo $(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME) --kubeconfig $(HOME)/.kube/config; \
				sudo chown $$(id -u):$$(id -g) $(HOME)/.kube/config; \
				SUCCESS=1; \
				break; \
			else \
				echo "⚠️  Attempt $$RETRY_COUNT failed"; \
				if [ $$RETRY_COUNT -lt $$MAX_RETRIES ]; then \
					echo "🔄 Cleaning up and retrying in 10 seconds..."; \
					sudo $(KIND) delete cluster --name $(KIND_CLUSTER_NAME) 2>/dev/null || true; \
					sudo docker rm -f $$(sudo docker ps -aq --filter "label=io.x-k8s.kind.cluster=$(KIND_CLUSTER_NAME)") 2>/dev/null || true; \
					sleep 10; \
				fi; \
			fi; \
		else \
			$(KIND) delete cluster --name $(KIND_CLUSTER_NAME) 2>/dev/null || true; \
			sleep 5; \
			if $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config.yaml --wait 5m; then \
				echo "✅ KIND cluster created successfully (1 control-plane + 3 workers)"; \
				echo "🔧 Setting kubectl context..."; \
				$(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME); \
				SUCCESS=1; \
				break; \
			else \
				echo "⚠️  Attempt $$RETRY_COUNT failed"; \
				if [ $$RETRY_COUNT -lt $$MAX_RETRIES ]; then \
					echo "🔄 Cleaning up and retrying in 10 seconds..."; \
					$(KIND) delete cluster --name $(KIND_CLUSTER_NAME) 2>/dev/null || true; \
					docker rm -f $$(docker ps -aq --filter "label=io.x-k8s.kind.cluster=$(KIND_CLUSTER_NAME)") 2>/dev/null || true; \
					sleep 10; \
				fi; \
			fi; \
		fi; \
	done; \
	if [ "$$SUCCESS" != "1" ]; then \
		echo "❌ Failed to create cluster after $$MAX_RETRIES attempts"; \
		exit 1; \
	fi
	@echo "⏳ Waiting for all nodes to become Ready..."
	@kubectl wait --for=condition=Ready nodes --all --timeout=180s || echo "⚠️  Some nodes not ready yet, continuing..."
	@kubectl cluster-info --context kind-$(KIND_CLUSTER_NAME)
	@echo ""
	@echo "📊 Cluster nodes:"
	@kubectl get nodes

# Load Docker images into KIND
kind-load-images: kind-load-external-images
	@echo "🔨 Building Docker images..."
	@# Check Docker access and set USE_SUDO accordingly
	@# Using --network=host to fix DNS resolution issues in Docker builds
	@if ! docker ps >/dev/null 2>&1; then \
		echo "⚠️  Docker requires elevated permissions. Will use sudo."; \
		sudo $(DOCKER) build --network=host -t $(IMAGE_PREFIX)-queue:$(VERSION) -f deployments/docker/Dockerfile.queue . && \
		sudo $(DOCKER) build --network=host -t $(IMAGE_PREFIX)-streamer:$(VERSION) -f deployments/docker/Dockerfile.streamer . && \
		sudo $(DOCKER) build --network=host -t $(IMAGE_PREFIX)-collector:$(VERSION) -f deployments/docker/Dockerfile.collector . && \
		sudo $(DOCKER) build --network=host -t $(IMAGE_PREFIX)-api:$(VERSION) -f deployments/docker/Dockerfile.api . && \
		echo "✅ Docker images built successfully" && \
		echo "📦 Loading Docker images into KIND cluster..." && \
		sudo $(KIND) load docker-image $(IMAGE_PREFIX)-queue:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		sudo $(KIND) load docker-image $(IMAGE_PREFIX)-streamer:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		sudo $(KIND) load docker-image $(IMAGE_PREFIX)-collector:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		sudo $(KIND) load docker-image $(IMAGE_PREFIX)-api:$(VERSION) --name $(KIND_CLUSTER_NAME); \
	else \
		$(DOCKER) build --network=host -t $(IMAGE_PREFIX)-queue:$(VERSION) -f deployments/docker/Dockerfile.queue . && \
		$(DOCKER) build --network=host -t $(IMAGE_PREFIX)-streamer:$(VERSION) -f deployments/docker/Dockerfile.streamer . && \
		$(DOCKER) build --network=host -t $(IMAGE_PREFIX)-collector:$(VERSION) -f deployments/docker/Dockerfile.collector . && \
		$(DOCKER) build --network=host -t $(IMAGE_PREFIX)-api:$(VERSION) -f deployments/docker/Dockerfile.api . && \
		echo "✅ Docker images built successfully" && \
		echo "📦 Loading Docker images into KIND cluster..." && \
		$(KIND) load docker-image $(IMAGE_PREFIX)-queue:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		$(KIND) load docker-image $(IMAGE_PREFIX)-streamer:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		$(KIND) load docker-image $(IMAGE_PREFIX)-collector:$(VERSION) --name $(KIND_CLUSTER_NAME) && \
		$(KIND) load docker-image $(IMAGE_PREFIX)-api:$(VERSION) --name $(KIND_CLUSTER_NAME); \
	fi
	@echo "✅ Images loaded into KIND cluster"

# Pre-pull and load external images into KIND
# This fixes DNS issues inside KIND cluster nodes
SPILO_IMAGE := ghcr.io/zalando/spilo-17:4.0-p3
BUSYBOX_IMAGE := busybox:1.36
POSTGRES_IMAGE := postgres:16-alpine
kind-load-external-images:
	@echo "📦 Pre-pulling external images for KIND cluster..."
	@if ! docker ps >/dev/null 2>&1; then \
		echo "⚠️  Docker requires elevated permissions. Will use sudo."; \
		echo "📥 Pulling Spilo image: $(SPILO_IMAGE)"; \
		sudo $(DOCKER) pull $(SPILO_IMAGE) && \
		echo "📥 Pulling Busybox image: $(BUSYBOX_IMAGE)"; \
		sudo $(DOCKER) pull $(BUSYBOX_IMAGE) && \
		echo "📥 Pulling Postgres image: $(POSTGRES_IMAGE)"; \
		sudo $(DOCKER) pull $(POSTGRES_IMAGE) && \
		echo "📦 Loading images into KIND cluster..." && \
		sudo $(KIND) load docker-image $(SPILO_IMAGE) --name $(KIND_CLUSTER_NAME) && \
		sudo $(KIND) load docker-image $(BUSYBOX_IMAGE) --name $(KIND_CLUSTER_NAME) && \
		sudo $(KIND) load docker-image $(POSTGRES_IMAGE) --name $(KIND_CLUSTER_NAME); \
	else \
		echo "📥 Pulling Spilo image: $(SPILO_IMAGE)"; \
		$(DOCKER) pull $(SPILO_IMAGE) && \
		echo "📥 Pulling Busybox image: $(BUSYBOX_IMAGE)"; \
		$(DOCKER) pull $(BUSYBOX_IMAGE) && \
		echo "📥 Pulling Postgres image: $(POSTGRES_IMAGE)"; \
		$(DOCKER) pull $(POSTGRES_IMAGE) && \
		echo "📦 Loading images into KIND cluster..." && \
		$(KIND) load docker-image $(SPILO_IMAGE) --name $(KIND_CLUSTER_NAME) && \
		$(KIND) load docker-image $(BUSYBOX_IMAGE) --name $(KIND_CLUSTER_NAME) && \
		$(KIND) load docker-image $(POSTGRES_IMAGE) --name $(KIND_CLUSTER_NAME); \
	fi
	@echo "✅ External images loaded into KIND cluster"

# Deploy to KIND using Helm (primary method)
kind-deploy: helm-deploy

# Create a simple single-node KIND cluster (for troubleshooting/low-resource systems)
kind-create-simple:
	@echo "🎯 Creating simple single-node KIND cluster: $(KIND_CLUSTER_NAME)..."
	@mkdir -p $(HOME)/.kube
	@USE_SUDO=0; \
	if ! docker ps >/dev/null 2>&1; then \
		echo "⚠️  Docker requires elevated permissions. Will use sudo."; \
		USE_SUDO=1; \
	fi; \
	if [ "$$USE_SUDO" = "1" ]; then \
		if sudo $(KIND) get clusters 2>/dev/null | grep -q $(KIND_CLUSTER_NAME); then \
			echo "⚠️  Cluster $(KIND_CLUSTER_NAME) already exists. Deleting..."; \
			sudo $(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
		fi; \
		sudo $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config-simple.yaml || exit 1; \
		echo "✅ Single-node KIND cluster created successfully"; \
		echo "🔧 Setting kubectl context for current user..."; \
		sudo $(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME) --kubeconfig $(HOME)/.kube/config; \
		sudo chown $$(id -u):$$(id -g) $(HOME)/.kube/config; \
	else \
		if $(KIND) get clusters 2>/dev/null | grep -q $(KIND_CLUSTER_NAME); then \
			echo "⚠️  Cluster $(KIND_CLUSTER_NAME) already exists. Deleting..."; \
			$(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
		fi; \
		$(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config-simple.yaml || exit 1; \
		echo "✅ Single-node KIND cluster created successfully"; \
		echo "🔧 Setting kubectl context..."; \
		$(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME); \
	fi
	@echo "⏳ Waiting for node to become Ready..."
	@kubectl wait --for=condition=Ready nodes --all --timeout=120s || true
	@kubectl cluster-info --context kind-$(KIND_CLUSTER_NAME)
	@echo ""
	@echo "📊 Cluster nodes:"
	@kubectl get nodes

# Create a 2-node KIND cluster (1 control-plane + 1 worker) - lighter on resources
kind-create-2node:
	@echo "🎯 Creating 2-node KIND cluster: $(KIND_CLUSTER_NAME) (1 control-plane + 1 worker)..."
	@mkdir -p $(HOME)/.kube
	@USE_SUDO=0; \
	if ! docker ps >/dev/null 2>&1; then \
		echo "⚠️  Docker requires elevated permissions. Will use sudo."; \
		USE_SUDO=1; \
	fi; \
	if [ "$$USE_SUDO" = "1" ]; then \
		if sudo $(KIND) get clusters 2>/dev/null | grep -q $(KIND_CLUSTER_NAME); then \
			echo "⚠️  Cluster $(KIND_CLUSTER_NAME) already exists. Deleting..."; \
			sudo $(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
		fi; \
		sudo $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config-2node.yaml || exit 1; \
		echo "✅ 2-node KIND cluster created successfully"; \
		echo "🔧 Setting kubectl context for current user..."; \
		sudo $(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME) --kubeconfig $(HOME)/.kube/config; \
		sudo chown $$(id -u):$$(id -g) $(HOME)/.kube/config; \
	else \
		if $(KIND) get clusters 2>/dev/null | grep -q $(KIND_CLUSTER_NAME); then \
			echo "⚠️  Cluster $(KIND_CLUSTER_NAME) already exists. Deleting..."; \
			$(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
		fi; \
		$(KIND) create cluster --name $(KIND_CLUSTER_NAME) --config deployments/kind/kind-config-2node.yaml || exit 1; \
		echo "✅ 2-node KIND cluster created successfully"; \
		echo "🔧 Setting kubectl context..."; \
		$(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME); \
	fi
	@echo "⏳ Waiting for nodes to become Ready..."
	@kubectl wait --for=condition=Ready nodes --all --timeout=120s || true
	@kubectl cluster-info --context kind-$(KIND_CLUSTER_NAME)
	@echo ""
	@echo "📊 Cluster nodes:"
	@kubectl get nodes

# Complete KIND setup (create 4-node cluster + deploy with Helm)
kind-setup: kind-create kind-load-images helm-deploy
	@echo "✅ KIND cluster setup complete!"

# Port forward API service (though NodePort already exposes it)
kind-port-forward:
	@echo "🔌 Port forwarding API service to localhost:8080..."
	@echo "Note: API is already accessible via NodePort on localhost:8080"
	@kubectl port-forward -n telemetry svc/telemetry-api 8080:8080

# View logs from all services
kind-logs:
	@echo "📋 Service logs:"
	@echo "\n=== Queue Logs ==="
	@kubectl logs -n telemetry -l app=telemetry-queue --tail=50
	@echo "\n=== Streamer Logs ==="
	@kubectl logs -n telemetry -l app=telemetry-streamer --tail=50
	@echo "\n=== Collector Logs ==="
	@kubectl logs -n telemetry -l app=telemetry-collector --tail=50
	@echo "\n=== API Logs ==="
	@kubectl logs -n telemetry -l app=telemetry-api --tail=50

# Scale streamers and collectors (now uses Helm)
kind-scale-streamer: helm-scale-streamer

kind-scale-collector: helm-scale-collector

# Delete deployment (now uses Helm)
kind-undeploy: helm-undeploy

# Delete KIND cluster
kind-delete:
	@echo "🗑️  Deleting KIND cluster: $(KIND_CLUSTER_NAME)..."
	@if ! docker ps >/dev/null 2>&1; then \
		sudo $(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
	else \
		$(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
	fi
	@echo "✅ KIND cluster deleted"

# ==============================================================================
# CODE QUALITY
# ==============================================================================

# Install swag for OpenAPI/Swagger generation
install-swag:
	@echo "🔍 Checking swag installation..."
	@export PATH=/usr/local/go/bin:$(GOBIN):$$PATH && \
	if [ ! -f $(GOBIN)/swag ]; then \
		echo "📦 Installing swag..."; \
		$(GO) install github.com/swaggo/swag/cmd/swag@latest; \
		echo "✅ swag installed at $(GOBIN)/swag"; \
	else \
		echo "✅ swag already installed"; \
	fi

# Generate OpenAPI/Swagger documentation
openapi: install-swag
	@echo "📝 Generating OpenAPI/Swagger documentation..."
	@mkdir -p docs/swagger
	@export PATH=/usr/local/go/bin:$(GOBIN):$$PATH && \
	export CGO_ENABLED=0 && \
	$(GOBIN)/swag init \
		--generalInfo cmd/api/main.go \
		--output docs/swagger \
		--parseDependency \
		--parseInternal \
		--parseDepth 2
	@echo "✅ OpenAPI documentation generated at docs/swagger/"
	@echo "   - docs/swagger/swagger.json"
	@echo "   - docs/swagger/swagger.yaml"
	@echo "   - docs/swagger/docs.go"

# Linting
lint:
	@echo "🔍 Running golangci-lint..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --timeout 5m ./...; \
	else \
		echo "⚠️  golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.55.2"; \
	fi

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@export PATH=/usr/local/go/bin:$$PATH && \
	$(GO) fmt ./... && \
	gofmt -s -w .
	@echo "✅ Code formatted"

# ==============================================================================
# CLEANUP
# ==============================================================================

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@rm -rf docs/swagger/
	@export PATH=/usr/local/go/bin:$$PATH && $(GO) clean
	@echo "✅ Clean completed"

# Clean everything including KIND cluster
clean-all: clean kind-delete
	@echo "🧹 Deep cleaning..."
	@if ! docker ps >/dev/null 2>&1; then \
		sudo docker system prune -f; \
	else \
		docker system prune -f; \
	fi
	@echo "✅ Deep clean completed"

# ==============================================================================
# HELP
# ==============================================================================

# Help
help:
	@echo "🚀 GPU Telemetry Pipeline - Makefile Commands"
	@echo ""
	@echo "📦 SETUP & INSTALLATION (CROSS-PLATFORM: macOS + Linux):"
	@echo "  make setup                 - Complete setup (installs Go $(GO_VERSION), Helm, KIND, kubectl)"
	@echo "  make install-go            - Install Go $(GO_VERSION) (pre-built binary)"
	@echo "  make install-tools         - Install protoc, Helm, KIND, kubectl (pre-built binaries)"
	@echo "  make check-system          - Check system requirements (only needs curl and tar)"
	@echo "  Detected OS: $(OS), Arch: $(ARCH)"
	@echo "  ⚠️  Windows users: Use WSL (Windows Subsystem for Linux)"
	@echo ""
	@echo "🔧 BUILD & GENERATE:"
	@echo "  make proto                 - Generate protobuf code"
	@echo "  make deps                  - Install Go dependencies"
	@echo "  make build                 - Build all services"
	@echo ""
	@echo "🧪 TESTING:"
	@echo "  make test                  - Run unit tests"
	@echo "  make test-system           - Run system tests (requires deployed cluster)"
	@echo "  make test-failover         - Run HA failover test (deletes primary pod)"
	@echo "  make coverage              - Run tests with coverage report"
	@echo ""
	@echo "☸️  HELM DEPLOYMENT (PRIMARY METHOD):"
	@echo "  make helm-deploy           - Deploy with Patroni HA (default, production-grade)"
	@echo "  make helm-scale-streamer   - Scale streamer replicas (REPLICAS=N)"
	@echo "  make helm-scale-collector  - Update collector HPA limits (MIN=N MAX=N)"
	@echo "  make helm-set-batch-size   - Configure collector batch size (BATCH_SIZE=N)"
	@echo "  make helm-stress-test      - Apply stress test configuration"
	@echo "  make helm-status           - Show Helm release status"
	@echo "  make helm-undeploy         - Uninstall Helm release"
	@echo ""
	@echo "📈 COLLECTOR SCALING:"
	@echo "  make collector-force-replicas REPLICAS=N  - Force exact replica count (1-10)"
	@echo "  make collector-scale-max                  - Quick scale to 10 replicas"
	@echo "  make collector-scale-no-hpa REPLICAS=N    - Scale without HPA (pauses HPA)"
	@echo "  make collector-enable-hpa                 - Re-enable HPA after manual scaling"
	@echo ""
	@echo "🐘 PATRONI HA:"
	@echo "  make patroni-status        - Check Patroni cluster status (all pods)"
	@echo "  make patroni-switchover    - Perform planned failover (zero-downtime)"
	@echo "  make deployment-status     - Check all deployment status"
	@echo "  make cluster-health        - Full cluster health check"
	@echo ""
	@echo "☸️  KIND CLUSTER:"
	@echo "  make kind-create           - Create 4-node KIND cluster (1M+3W, may have issues)"
	@echo "  make kind-create-2node     - Create 2-node KIND cluster (1M+1W, recommended)"
	@echo "  make kind-create-simple    - Create single-node KIND cluster (minimal)"
	@echo "  make kind-load-images      - Build and load Docker images into KIND"
	@echo "  make kind-deploy           - Deploy using Helm (alias for helm-deploy)"
	@echo "  make kind-setup            - Complete setup: 2-node cluster + images + deploy"
	@echo "  make kind-logs             - View logs from all services"
	@echo "  make kind-scale-streamer   - Scale streamer replicas (alias for helm-scale-streamer)"
	@echo "  make kind-scale-collector  - Update collector HPA (alias for helm-scale-collector)"
	@echo "  make kind-undeploy         - Uninstall deployment (alias for helm-undeploy)"
	@echo "  make kind-delete           - Delete KIND cluster"
	@echo ""
	@echo "🔍 CODE QUALITY:"
	@echo "  make lint                  - Run linter"
	@echo "  make fmt                   - Format code"
	@echo "  make openapi               - Generate OpenAPI/Swagger documentation"
	@echo ""
	@echo "🧹 CLEANUP:"
	@echo "  make clean                 - Clean build artifacts"
	@echo "  make clean-all             - Clean everything (KIND cluster)"
	@echo ""
	@echo "📖 QUICK START (ANY LINUX DISTRO):"
	@echo "  1. make setup              # Install Go $(GO_VERSION), Helm, tools"
	@echo "  2. make kind-setup         # Create cluster and deploy with Patroni HA"
	@echo "  3. make patroni-status     # Verify cluster health"
	@echo "  4. curl http://localhost:8080/health"
	@echo ""
	@echo "📈 ADVANCED:"
	@echo "  - Scale streamer: make helm-scale-streamer REPLICAS=5"
	@echo "  - Update collector HPA: make helm-scale-collector MIN=3 MAX=10"
	@echo "  - Force exact collectors: make collector-force-replicas REPLICAS=10"
	@echo "  - Quick max collectors: make collector-scale-max"
	@echo "  - Scale without HPA: make collector-scale-no-hpa REPLICAS=10"
	@echo "  - View HPA status: kubectl get hpa -n telemetry"
	@echo ""
	@echo "For more details, see README.md"

