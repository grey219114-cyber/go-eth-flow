# Data Model: Ethereum On-Chain Data Indexer

**Date**: 2025-12-07
**Feature**: Ethereum On-Chain Data Indexer & API Service

## Entities

### 1. IndexedEvent
Represents a captured blockchain event stored in the database.

**Fields**:
- `event_id` (UUID, primary key): Unique identifier for this event record
- `block_number` (bigint): Blockchain block number where event occurred
- `block_timestamp` (timestamp): Block timestamp (when block was mined)
- `transaction_hash` (varchar(66)): Transaction hash (0x-prefixed hex)
- `log_index` (integer): Log index within transaction (0-based)
- `contract_address` (varchar(42)): Smart contract address (0x-prefixed hex)
- `event_signature` (varchar(66)): Event signature (keccak256 hash of event signature)
- `event_name` (varchar(255)): Human-readable event name (e.g., "Transfer")
- `event_parameters` (jsonb): Decoded event parameters as JSON
- `network` (varchar(50)): Ethereum network (e.g., "mainnet", "sepolia")
- `indexed_at` (timestamp): When this event was indexed by our system
- `created_at` (timestamp): When this record was created (same as indexed_at initially)

**Indexes**:
- Primary: `event_id`
- Unique: `(network, transaction_hash, log_index)` - prevents duplicates
- Query: `(network, contract_address, block_number)` - for contract-specific queries
- Query: `(network, block_number)` - for block range queries
- Query: `(network, event_signature)` - for event type queries
- Query: `(network, block_timestamp)` - for time-based queries

**Validation Rules**:
- `transaction_hash` must match regex `^0x[0-9a-fA-F]{64}$`
- `contract_address` must match regex `^0x[0-9a-fA-F]{40}$`
- `block_number` must be positive integer
- `log_index` must be non-negative integer
- `network` must be in allowed networks list

### 2. ContractMonitor
Represents a configured smart contract to monitor for events.

**Fields**:
- `monitor_id` (UUID, primary key): Unique identifier for this monitor
- `contract_address` (varchar(42)): Smart contract address (0x-prefixed hex)
- `network` (varchar(50)): Ethereum network to monitor on
- `contract_name` (varchar(255)): Human-readable contract name (optional)
- `abi_hash` (varchar(64)): SHA256 hash of contract ABI JSON (for change detection)
- `abi_json` (text): Full contract ABI JSON (for event decoding)
- `events_to_monitor` (jsonb): List of event signatures to monitor (empty = all events)
- `start_block` (bigint): Block number to start indexing from (null = current)
- `last_processed_block` (bigint): Last block processed for this contract
- `is_active` (boolean): Whether monitoring is active
- `created_at` (timestamp): When this monitor was created
- `updated_at` (timestamp): When this monitor was last updated

**Indexes**:
- Primary: `monitor_id`
- Unique: `(network, contract_address)` - one monitor per contract per network
- Query: `(network, is_active)` - for active monitors lookup
- Query: `(created_at)` - for audit purposes

**Validation Rules**:
- `contract_address` must match regex `^0x[0-9a-fA-F]{40}$`
- `network` must be in allowed networks list
- `events_to_monitor` must be valid JSON array of event signatures
- `abi_json` must be valid JSON array

### 3. APIRequest
Audit log of API requests (optional, for monitoring and analytics).

**Fields**:
- `request_id` (UUID, primary key): Unique identifier for this request
- `api_key` (varchar(255)): API key used (null if no authentication)
- `endpoint` (varchar(255)): API endpoint called (e.g., "/api/v1/events")
- `http_method` (varchar(10)): HTTP method (GET, POST, etc.)
- `status_code` (integer): HTTP status code returned
- `filters_applied` (jsonb): Query filters applied (contract, date range, etc.)
- `response_count` (integer): Number of items returned in response
- `processing_time_ms` (integer): Request processing time in milliseconds
- `user_agent` (text): HTTP User-Agent header
- `client_ip` (inet): Client IP address
- `requested_at` (timestamp): When request was made
- `completed_at` (timestamp): When request completed

**Indexes**:
- Primary: `request_id`
- Query: `(requested_at)` - for time-based analytics
- Query: `(endpoint, status_code)` - for endpoint performance
- Query: `(api_key)` - for usage tracking per key

### 4. NetworkConfig
Configuration for supported Ethereum networks.

**Fields**:
- `network_id` (UUID, primary key): Unique identifier
- `network_name` (varchar(50)): Human-readable name (e.g., "mainnet", "sepolia")
- `chain_id` (bigint): Ethereum chain ID (1 for mainnet, 11155111 for sepolia, etc.)
- `rpc_url` (text): JSON-RPC endpoint URL
- `ws_url` (text): WebSocket endpoint URL (optional, for real-time)
- `block_time_seconds` (integer): Average block time in seconds
- `is_active` (boolean): Whether this network is active
- `created_at` (timestamp): When this config was created
- `updated_at` (timestamp): When this config was last updated

**Indexes**:
- Primary: `network_id`
- Unique: `(network_name)` - network names must be unique
- Unique: `(chain_id)` - chain IDs must be unique

## Relationships

1. **ContractMonitor → IndexedEvent**: One-to-many
   - One ContractMonitor can have many IndexedEvents
   - Foreign key: `(IndexedEvent.network, IndexedEvent.contract_address)` references `(ContractMonitor.network, ContractMonitor.contract_address)`

2. **NetworkConfig → ContractMonitor**: One-to-many
   - One NetworkConfig can have many ContractMonitors
   - Foreign key: `ContractMonitor.network` references `NetworkConfig.network_name`

3. **NetworkConfig → IndexedEvent**: One-to-many
   - One NetworkConfig can have many IndexedEvents
   - Foreign key: `IndexedEvent.network` references `NetworkConfig.network_name`

## State Transitions

### ContractMonitor States
```
Created → Active → (Paused) → Active → Deleted
```
- **Created**: Monitor created but not yet processing
- **Active**: Actively monitoring for events
- **Paused**: Temporarily stopped (manual pause or error)
- **Deleted**: Soft-deleted, no longer monitoring

### Indexing Process
```
Block fetched → Events extracted → Decoded → Validated → Stored
```
- Each step has error handling and retry logic
- Failed events are logged for manual review

## Data Retention

- **IndexedEvent**: Kept indefinitely (per research decision)
- **ContractMonitor**: Kept while active, soft-deleted when removed
- **APIRequest**: Optional retention policy (e.g., 90 days for analytics)
- **NetworkConfig**: Kept while configured, archived when removed

## Migration Considerations

1. **Initial schema**: Supports basic indexing and querying
2. **Future enhancements**:
   - Partitioning IndexedEvent by network and/or date range
   - TimescaleDB extension for time-series optimization
   - Full-text search on event parameters
   - Materialized views for common query patterns