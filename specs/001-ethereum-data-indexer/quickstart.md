# Quickstart Guide: Ethereum On-Chain Data Indexer

**Date**: 2025-12-07
**Feature**: Ethereum On-Chain Data Indexer & API Service

## Overview

This guide helps you get started with the Ethereum On-Chain Data Indexer. The system indexes smart contract events from Ethereum blockchains and provides REST APIs for querying the indexed data.

## Prerequisites

### Software Requirements
- **Go 1.21+**: [Download Go](https://go.dev/dl/)
- **Docker & Docker Compose**: For running dependencies
- **PostgreSQL 14+**: Primary database (included in Docker setup)
- **Ethereum Node Access**: JSON-RPC endpoint (local node or service like Infura/Alchemy)

### API Access
- No authentication required for initial version
- API base URL: `http://localhost:8080/api/v1`

## Quick Setup

### 1. Clone and Build
```bash
# Clone the repository
git clone <repository-url>
cd ethereum-indexer

# Build the project
make build

# Or build directly
go build ./cmd/indexer
go build ./cmd/api
```

### 2. Start Dependencies with Docker
```bash
# Start PostgreSQL and admin UI
docker-compose up -d

# Verify services are running
docker-compose ps
```

### 3. Configure the Indexer
Create `configs/config.yaml`:
```yaml
# Database configuration
database:
  host: localhost
  port: 5432
  user: indexer
  password: indexerpass
  name: indexer_db
  sslmode: disable

# Ethereum node configuration
ethereum:
  networks:
    mainnet:
      chain_id: 1
      rpc_url: "https://eth-mainnet.g.alchemy.com/v2/your-api-key"
      ws_url: "wss://eth-mainnet.g.alchemy.com/v2/your-api-key"
    sepolia:
      chain_id: 11155111
      rpc_url: "https://eth-sepolia.g.alchemy.com/v2/your-api-key"

# Server configuration
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

# Indexing configuration
indexing:
  batch_size: 100
  max_retries: 3
  retry_delay: "5s"
  reorg_depth: 7
```

### 4. Initialize Database
```bash
# Run migrations
make migrate-up

# Or manually
go run scripts/migrate/main.go up
```

### 5. Start the Services
```bash
# Start indexer (in one terminal)
./indexer --config configs/config.yaml

# Start API server (in another terminal)
./api --config configs/config.yaml
```

## Basic Usage Examples

### 1. Configure a Contract to Monitor
```bash
# Monitor USDC contract on mainnet
curl -X POST http://localhost:8080/api/v1/monitors \
  -H "Content-Type: application/json" \
  -d '{
    "contract_address": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
    "network": "mainnet",
    "contract_name": "USDC Token",
    "abi_json": "[{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false}]}]",
    "events_to_monitor": ["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"]
  }'
```

### 2. Query Indexed Events
```bash
# Get recent Transfer events for USDC
curl "http://localhost:8080/api/v1/events?\
  contract_address=0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48&\
  network=mainnet&\
  event_signature=0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef&\
  limit=10"

# Get events within time range
curl "http://localhost:8080/api/v1/events?\
  from_time=2025-12-01T00:00:00Z&\
  to_time=2025-12-07T23:59:59Z&\
  limit=100"
```

### 3. Check System Health
```bash
# Overall health
curl http://localhost:8080/api/v1/health

# Readiness probe
curl http://localhost:8080/api/v1/health/readiness

# System statistics
curl http://localhost:8080/api/v1/stats
```

### 4. Manage Monitors
```bash
# List all monitors
curl http://localhost:8080/api/v1/monitors

# Get specific monitor
curl http://localhost:8080/api/v1/monitors/{monitor-id}

# Update monitor
curl -X PUT http://localhost:8080/api/v1/monitors/{monitor-id} \
  -H "Content-Type: application/json" \
  -d '{"is_active": false}'

# Delete monitor
curl -X DELETE http://localhost:8080/api/v1/monitors/{monitor-id}
```

## Development Workflow

### Running Tests
```bash
# Unit tests
go test ./internal/...

# Integration tests (requires Docker)
make test-integration

# All tests
make test
```

### Code Quality
```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Run pre-commit hooks
pre-commit run --all-files
```

### Local Development with Hot Reload
```bash
# Install air for hot reload
go install github.com/cosmtrek/air@latest

# Run indexer with hot reload
air -c .air.indexer.toml

# Run API with hot reload
air -c .air.api.toml
```

## Docker Deployment

### Build Docker Images
```bash
# Build all images
docker-compose build

# Or build specific service
docker build -t ethereum-indexer:latest -f Dockerfile.indexer .
docker build -t ethereum-api:latest -f Dockerfile.api .
```

### Production Deployment
```yaml
# docker-compose.prod.yml
version: '3.8'
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: indexer_db
      POSTGRES_USER: indexer
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U indexer"]
      interval: 10s
      timeout: 5s
      retries: 5

  indexer:
    image: ethereum-indexer:latest
    environment:
      CONFIG_PATH: /app/configs/config.prod.yaml
      DB_PASSWORD: ${DB_PASSWORD}
      ETH_NODE_URL: ${ETH_NODE_URL}
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped

  api:
    image: ethereum-api:latest
    environment:
      CONFIG_PATH: /app/configs/config.prod.yaml
      DB_PASSWORD: ${DB_PASSWORD}
    ports:
      - "8080:8080"
    depends_on:
      - postgres
      - indexer
    restart: unless-stopped

volumes:
  postgres_data:
```

## Monitoring and Troubleshooting

### Check Logs
```bash
# Indexer logs
docker-compose logs indexer

# API logs
docker-compose logs api

# Database logs
docker-compose logs postgres

# Follow logs in real-time
docker-compose logs -f indexer
```

### Common Issues

1. **Database Connection Failed**
   ```bash
   # Check if PostgreSQL is running
   docker-compose ps postgres

   # Test connection
   PGPASSWORD=indexerpass psql -h localhost -U indexer -d indexer_db -c "SELECT 1"
   ```

2. **Ethereum Node Unreachable**
   - Verify RPC URL is correct
   - Check if API key has sufficient permissions
   - Test connection: `curl -X POST ${RPC_URL} -H "Content-Type: application/json" -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'`

3. **Indexer Not Processing Blocks**
   ```bash
   # Check health endpoint
   curl http://localhost:8080/api/v1/health

   # Check monitor status
   curl http://localhost:8080/api/v1/monitors
   ```

### Performance Monitoring
```bash
# Check database size
docker-compose exec postgres psql -U indexer -d indexer_db -c "SELECT pg_size_pretty(pg_database_size('indexer_db'));"

# Check event count
curl http://localhost:8080/api/v1/stats | jq '.events_total'

# Monitor API response times
curl http://localhost:8080/api/v1/stats | jq '.avg_response_time_ms'
```

## Next Steps

1. **Add Authentication**: Implement API key authentication for production
2. **Enable Real-time Updates**: Configure WebSocket support for event streaming
3. **Set Up Monitoring**: Add Prometheus metrics and Grafana dashboards
4. **Configure Alerts**: Set up alerting for indexer failures or performance issues
5. **Backup Strategy**: Implement database backups and disaster recovery

## Getting Help

- Check logs: `docker-compose logs [service]`
- Health check: `curl http://localhost:8080/api/v1/health`
- API documentation: `http://localhost:8080/api/v1/docs` (when Swagger UI is enabled)
- Open issues on GitHub repository