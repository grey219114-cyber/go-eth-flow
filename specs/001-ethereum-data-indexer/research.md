# Research & Decisions: Ethereum On-Chain Data Indexer

**Date**: 2025-12-07
**Feature**: Ethereum On-Chain Data Indexer & API Service
**Context**: Resolving NEEDS CLARIFICATION items from specification and technical context

## 1. Ethereum Network Support

**Question**: Which Ethereum networks should the indexer support? (mainnet only, testnets, or multiple networks?)

**Research**:
- **Mainnet only**: Production data only, cannot test with fake tokens, simplest implementation
- **Mainnet + testnets**: Allows testing with fake tokens, supports development workflow
- **Configurable (any EVM network)**: Most flexible, supports Polygon, Arbitrum, etc., but most complex

**Industry Analysis**:
- Most blockchain indexers support multiple networks (The Graph, Covalent, etc.)
- Testnets essential for development and testing without real ETH
- EVM compatibility means supporting other chains is relatively straightforward

**Decision**: Support configurable Ethereum networks with built-in support for mainnet and major testnets (Sepolia, Goerli)

**Rationale**:
1. Development requires testnet access for safe testing
2. Future expansion to other EVM chains is valuable
3. Configuration-based approach maintains simplicity for mainnet-only use cases

**Alternatives considered**:
- Mainnet only: Rejected because testing would require real ETH and real transactions
- Fixed set of networks: Rejected because new testnets emerge and other EVM chains may be needed

**Implementation**: Network configuration in `config.yaml` with chain ID, RPC URL, and network name.

---

## 2. Event Type Filtering

**Question**: What events should be indexed by default? (all events from configured contracts, or specific standard events like ERC-20 transfers?)

**Research**:
- **All events**: Maximum data capture, but may index irrelevant events and use more storage
- **Standard events only**: Focused on most useful data (ERC-20/ERC-721 transfers), less storage
- **Configurable per contract**: Most flexible, allows optimization, but more complex configuration

**Industry Analysis**:
- The Graph indexes all events by default but allows filtering
- Most users need standard token transfer events (ERC-20/ERC-721)
- Custom contract events are important for dApp-specific indexing

**Decision**: Index all events from configured contracts, with optimization for standard event patterns

**Rationale**:
1. Cannot predict which events users will need
2. Storage is relatively cheap compared to re-indexing
3. Can add filtering later if storage becomes an issue
4. Standard events (Transfer, Approval, etc.) can have optimized handling

**Alternatives considered**:
- Standard events only: Rejected because would miss custom contract events needed for dApps
- Configurable filtering: Accepted as future enhancement when needed

**Implementation**: Index all events, but recognize standard event signatures for optimized decoding and querying.

---

## 3. Data Retention Policy

**Question**: How long should indexed data be kept? (indefinite, 1 year, or configurable?)

**Research**:
- **Indefinite**: Simplest, no data loss, but storage grows without bound
- **Time-limited (e.g., 1 year)**: Controlled storage growth, but historical data limited
- **Configurable**: Most flexible, allows adjustment based on needs, more complex

**Industry Analysis**:
- Blockchain data is immutable and historical analysis is valuable
- Most indexers keep data indefinitely or offer archival solutions
- Storage costs decrease over time, making long-term retention feasible

**Decision**: Keep data indefinitely with optional archival/cleanup policies

**Rationale**:
1. Blockchain data is immutable - once lost, cannot be retrieved without re-syncing
2. Historical analysis is a key use case for indexed data
3. Can implement data pruning/archival later if storage becomes problematic
4. Simpler initial implementation (no cleanup logic needed)

**Alternatives considered**:
- 1-year retention: Rejected because would lose historical data needed for year-over-year analysis
- Configurable retention: Accepted as future enhancement when storage management needed

**Implementation**: No automatic deletion initially; add retention policies as optional feature later.

---

## 4. Go Ethereum Client Library Selection

**Research**: Which Go Ethereum library to use for JSON-RPC interactions?

**Options**:
1. **go-ethereum (geth)**: Official Ethereum client, most comprehensive, heavy dependencies
2. **ethereum/go-ethereum (client package)**: Lightweight client from geth, standard choice
3. **third-party clients**: Various lighter alternatives

**Decision**: Use `ethereum/go-ethereum` client package

**Rationale**:
1. Official and well-maintained
2. Standard choice in Go Ethereum ecosystem
3. Provides both JSON-RPC client and local node capabilities
4. Good documentation and community support

---

## 5. Database Selection for Event Storage

**Research**: Which database for storing indexed events?

**Options**:
1. **PostgreSQL**: Full-featured, JSON support, good for complex queries
2. **MySQL**: Similar to PostgreSQL, widely used
3. **TimescaleDB**: PostgreSQL extension for time-series, good for blockchain data
4. **ClickHouse**: Columnar, excellent for analytics queries

**Decision**: PostgreSQL with TimescaleDB extension as optional enhancement

**Rationale**:
1. PostgreSQL has excellent JSON support for event parameters
2. Relational model fits event data structure well
3. TimescaleDB can be added later for time-series optimization
4. Good Go driver support (`pgx` or `gorm`)

---

## 6. API Framework Selection

**Research**: Go web framework for REST API (user input specifies GoFiber)

**Options**:
1. **GoFiber**: Fast, Express-inspired, as specified in user input
2. **Gin**: Popular, performant, good middleware ecosystem
3. **Echo**: Minimalist, fast, good for APIs
4. **Standard library**: No dependencies, but more boilerplate

**Decision**: Use GoFiber as specified in user input

**Rationale**:
1. Explicitly requested by user
2. Fast and efficient
3. Good middleware support for logging, recovery, CORS
4. Active development and community

---

## Summary of Clarifications Applied

1. **Network support**: Configurable with mainnet + testnets built-in
2. **Event filtering**: Index all events with standard event optimization
3. **Data retention**: Keep indefinitely with optional archival later

These decisions resolve all NEEDS CLARIFICATION markers and provide a balanced approach between flexibility and simplicity for initial implementation.