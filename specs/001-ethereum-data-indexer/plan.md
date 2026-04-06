# Implementation Plan: Ethereum On-Chain Data Indexer & API Service

**Branch**: `001-ethereum-data-indexer` | **Date**: 2025-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-ethereum-data-indexer/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Build a Go-based Ethereum blockchain indexer that connects to Ethereum nodes via JSON-RPC, listens for smart contract events, stores them in a database, and provides RESTful APIs for querying the indexed data. The system will use GoFiber for the web framework and follow modular architecture principles for independent testing and deployment of indexing, API, and monitoring components.

## Technical Context

**Language/Version**: Go 1.21+ (as specified in user input: "Golang builds an indexer")
**Primary Dependencies**: GoFiber (web framework), Ethereum Go client libraries (go-ethereum), database driver (PostgreSQL/MySQL), structured logging (zap/slog)
**Storage**: PostgreSQL (preferred) or MySQL for persistent storage of indexed events and configuration
**Testing**: Go testing framework with testify/assert for assertions, dockertest for integration tests
**Target Platform**: Linux server (containerized deployment via Docker)
**Project Type**: Single backend service (indexer + API) - no frontend UI
**Performance Goals**:
- Index new blocks within 60 seconds of confirmation (spec SC-006)
- API response time <2 seconds for queries on 1M events (spec SC-002)
- Handle events from up to 100 smart contracts simultaneously (spec assumption)
- Process blockchain reorgs up to 7 blocks deep (spec assumption)

**Constraints**:
- MUST handle Ethereum node connection interruptions up to 5 minutes without data loss (spec SC-003)
- MUST maintain 99.9% event capture rate (spec SC-001)
- MUST provide health monitoring endpoints (spec FR-007)
- MUST handle blockchain reorganizations (spec FR-006)
- MUST support configurable Ethereum networks (mainnet + testnets) per research decision
- MUST index all events from configured contracts (with standard event optimization) per research decision
- MUST retain indexed data indefinitely (optional archival policies later) per research decision

**Scale/Scope**:
- Initial: Support for 100 smart contracts, 1M+ events in database
- API consumers: Developers building on indexed data (no direct end-users)
- Operators: System administrators configuring and monitoring indexer
- Growth path: Support for additional EVM chains, real-time event streaming, advanced query capabilities

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Modular Design ✓ PASS
- **Requirement**: Every feature component MUST be designed as a standalone, independently testable module
- **Compliance**: Plan separates indexing, API, and monitoring into distinct modules with clear interfaces
- **Evidence**: Technical Context specifies modular architecture; User Stories (US1, US2, US3) map to independent components

### II. CLI-First Interface ⚠️ PARTIAL
- **Requirement**: All core functionality MUST be accessible via command-line interface
- **Compliance**: Indexer configuration and management should have CLI, but API is HTTP-based
- **Action Needed**: Ensure indexer startup, configuration, and monitoring have CLI equivalents
- **Justification**: API service naturally HTTP-based; CLI for admin operations satisfies spirit of principle

### III. Test-First Development (NON-NEGOTIABLE) ✓ PASS
- **Requirement**: TDD mandatory; Tests written → User approved → Tests fail → Then implement
- **Compliance**: Testing framework specified (Go testing + testify/assert + dockertest)
- **Evidence**: Each User Story includes "Independent Test" criteria; Technical Context specifies testing approach

### IV. Integration Testing Focus ✓ PASS
- **Requirement**: Integration tests MUST cover module contracts, inter-service communication, shared schemas
- **Compliance**: Plan includes dockertest for integration testing; Edge cases defined for system integration
- **Evidence**: Edge cases section covers integration scenarios (node connectivity, reorgs, database issues)

### V. Observability & Versioning ✓ PASS
- **Requirement**: Structured logging REQUIRED; Semantic versioning enforced; Monitoring hooks from day one
- **Compliance**: Structured logging (zap/slog) specified; Health monitoring endpoints required (FR-007)
- **Evidence**: Technical Context includes structured logging; FR-007 mandates health monitoring

### Development Standards Check
- **Language**: Constitution specifies Python 3.11+ "unless project specifies otherwise" - User input specifies Go ✓
- **Testing**: Constitution specifies pytest; Plan uses Go testing framework - acceptable for Go project ✓
- **Code Quality**: Pre-commit hooks, documentation, containerization all align ✓
- **Security**: Input validation, no hardcoded secrets, audit logging addressed in assumptions ✓

**GATE STATUS**: ✅ PASS (with note on CLI-First partial compliance)

### Post-Design Re-evaluation

After Phase 1 design completion:

**CLI-First Interface Compliance Improved**:
- Quickstart guide includes CLI commands for setup and management
- Project structure includes `cmd/` directory for CLI executables
- Makefile provides CLI interface for common operations
- ✅ Now satisfies principle with CLI tools for administration

**Modular Design Verified**:
- Clear separation in `internal/` directory: `ethereum/`, `api/`, `database/`, `monitoring/`
- Independent executables: `cmd/indexer` and `cmd/api` can run separately
- ✅ Maintains modular architecture as designed

**Test-First Development**:
- Testing structure defined: `tests/unit/`, `tests/integration/`, `tests/contract/`
- Dockertest specified for integration testing
- ✅ Ready for TDD implementation

**Final Gate Status**: ✅ PASS (all principles satisfied)

## Project Structure

### Documentation (this feature)

```text
specs/001-ethereum-data-indexer/
├── spec.md              # Feature specification
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
├── checklists/          # Quality checklists
│   └── requirements.md  # Specification validation checklist
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
# Single Go project structure (Option 1)
cmd/
├── indexer/             # Main indexer application
│   └── main.go
└── api/                 # API server (could be combined or separate)
    └── main.go

internal/
├── config/              # Configuration management
├── database/            # Database layer (models, migrations, queries)
├── ethereum/            # Ethereum client and indexing logic
├── api/                 # HTTP API handlers and routes
├── monitoring/          # Health checks, metrics, logging
└── types/               # Shared type definitions

pkg/                     # Public packages (if any)
├── client/              # Go client library for the API
└── utils/               # Shared utilities

scripts/                 # Build, deployment, maintenance scripts
migrations/              # Database migration files
configs/                 # Configuration files (YAML/TOML/JSON)

tests/
├── unit/                # Unit tests
├── integration/         # Integration tests (with dockertest)
└── contract/            # API contract tests

Dockerfile               # Container definition
docker-compose.yml       # Local development with dependencies
go.mod                   # Go module definition
Makefile                 # Common tasks (build, test, run)
README.md                # Project documentation
```

**Structure Decision**: Single Go project structure selected because:
1. Feature is a backend service (indexer + API) with no frontend UI
2. Go projects conventionally use `cmd/` for executables, `internal/` for private code
3. Modular separation within `internal/` aligns with constitution's modular design principle
4. Clear separation between indexing service (`cmd/indexer`) and API service (`cmd/api`) allows independent deployment if needed

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
