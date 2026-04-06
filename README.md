# Ethereum On-Chain Data Indexer

A Go-based Ethereum blockchain indexer that connects to Ethereum nodes via JSON-RPC, listens for smart contract events, stores them in a database, and provides RESTful APIs for querying the indexed data.

## Features

- **Real-time Event Indexing**: Listen for smart contract events on Ethereum networks
- **Multi-network Support**: Configurable support for mainnet and testnets
- **RESTful API**: Query indexed events with various filters
- **Health Monitoring**: System health checks and performance metrics
- **Modular Architecture**: Separated indexing, API, and monitoring components
- **Containerized Deployment**: Docker support for easy deployment

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Ethereum      │    │   Indexer       │    │   PostgreSQL    │
│   Node (RPC)    │◄──►│   Service       │◄──►│   Database      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                        ┌─────────────────┐
                        │   REST API      │
                        │   Service       │
                        └─────────────────┘
                                │
                                ▼
                        ┌─────────────────┐
                        │   API Consumers │
                        │   (Developers)  │
                        └─────────────────┘
```

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 14+ (included in Docker setup)
- Ethereum node access (Infura/Alchemy or local node)

### Installation

1. **Clone and setup**:
   ```bash
   git clone <repository-url>
   cd ethereum-indexer
   make deps
   ```

2. **Configure**:
   ```bash
   cp configs/config.example.yaml configs/config.yaml
   # Edit config.yaml with your Ethereum node URLs
   ```

3. **Run with Docker**:
   ```bash
   docker-compose up -d
   ```

4. **Or run locally**:
   ```bash
   make migrate-up
   make run-indexer  # in one terminal
   make run-api      # in another terminal
   ```

## Configuration

Create `configs/config.yaml`:

```yaml
database:
  host: localhost
  port: 5432
  user: indexer
  password: indexerpass
  name: indexer_db
  sslmode: disable

ethereum:
  networks:
    mainnet:
      chain_id: 1
      rpc_url: "https://eth-mainnet.g.alchemy.com/v2/your-api-key"
    sepolia:
      chain_id: 11155111
      rpc_url: "https://eth-sepolia.g.alchemy.com/v2/your-api-key"

server:
  host: "0.0.0.0"
  port: 8080
```

## API Usage

### Query Events
```bash
curl "http://localhost:8080/api/v1/events?contract_address=0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48&network=mainnet&limit=10"
```

### Create Monitor
```bash
curl -X POST http://localhost:8080/api/v1/monitors \
  -H "Content-Type: application/json" \
  -d '{
    "contract_address": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
    "network": "mainnet",
    "contract_name": "USDC Token",
    "abi_json": "[{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false}]}]"
  }'
```

### Health Check
```bash
curl http://localhost:8080/api/v1/health
```

## Development

### Project Structure
```
cmd/
├── indexer/             # Main indexer application
└── api/                 # API server

internal/
├── config/              # Configuration management
├── database/            # Database layer
├── ethereum/            # Ethereum client and indexing
├── api/                 # HTTP API handlers
├── monitoring/          # Health checks and metrics
└── types/               # Shared type definitions

tests/
├── unit/                # Unit tests
├── integration/         # Integration tests
└── contract/            # API contract tests
```

### Common Commands

```bash
# Build
make build

# Test
make test

# Run locally
make run-indexer
make run-api

# Database migrations
make migrate-up
make migrate-down

# Docker
docker-compose up -d
docker-compose logs -f
```

### Testing

```bash
# Unit tests
make test-unit

# Integration tests (requires Docker)
make test-integration

# Contract tests
make test-contract
```

## Deployment

### Docker
```bash
docker-compose -f docker-compose.prod.yml up -d
```

### Kubernetes
```bash
kubectl apply -f k8s/
```

## API Documentation

Full OpenAPI specification available at `specs/001-ethereum-data-indexer/contracts/openapi.yaml`

Key endpoints:
- `GET /api/v1/events` - Query indexed events
- `GET /api/v1/events/{id}` - Get specific event
- `GET /api/v1/monitors` - List contract monitors
- `POST /api/v1/monitors` - Create new monitor
- `GET /api/v1/health` - System health check
- `GET /api/v1/stats` - System statistics

## Monitoring

- Health endpoints: `/api/v1/health`, `/api/v1/health/readiness`, `/api/v1/health/liveness`
- Metrics endpoint: `/api/v1/stats`
- Structured logging with zap/slog
- Prometheus metrics (planned)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Submit a pull request

## License

[MIT License](LICENSE)

## Support

- Issues: [GitHub Issues](https://github.com/your-org/ethereum-indexer/issues)
- Documentation: [Project Wiki](https://github.com/your-org/ethereum-indexer/wiki)