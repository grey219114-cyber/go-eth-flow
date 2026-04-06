---
description: "Task list for Ethereum on-chain data indexer implementation"
---

# Tasks: Ethereum On-Chain Data Indexer & API Service

**Input**: Design documents from `/specs/001-ethereum-data-indexer/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are REQUIRED per constitution (Test-First Development is NON-NEGOTIABLE)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Single Go project**: `cmd/`, `internal/`, `tests/` at repository root per plan.md structure
- **Executables**: `cmd/indexer/`, `cmd/api/`
- **Internal packages**: `internal/config/`, `internal/database/`, `internal/ethereum/`, `internal/api/`, `internal/monitoring/`, `internal/types/`

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create Go module and project structure per implementation plan in repository root
- [x] T002 [P] Initialize Go module with go.mod in repository root
- [x] T003 [P] Create basic directory structure: cmd/, internal/, tests/, scripts/, migrations/, configs/ in repository root
- [x] T004 [P] Create Dockerfile for indexer and API services in repository root
- [x] T005 [P] Create docker-compose.yml for local development in repository root
- [x] T006 [P] Create Makefile with common tasks (build, test, run, migrate) in repository root
- [x] T007 [P] Create README.md with project overview and setup instructions in repository root
- [x] T008 [P] Configure pre-commit hooks for code quality (gofmt, golangci-lint) in .pre-commit-config.yaml

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T009 Setup PostgreSQL database schema and migrations framework in migrations/
- [x] T010 [P] Create database migration for NetworkConfig table in migrations/001_network_config.sql
- [x] T011 [P] Create database migration for ContractMonitor table in migrations/002_contract_monitor.sql
- [x] T012 [P] Create database migration for IndexedEvent table in migrations/003_indexed_event.sql
- [x] T013 [P] Create database migration for APIRequest table in migrations/004_api_request.sql
- [x] T014 Implement database connection and configuration management in internal/config/database.go
- [x] T015 [P] Implement shared type definitions in internal/types/types.go
- [x] T016 [P] Implement structured logging setup with zap/slog in internal/monitoring/logger.go
- [x] T017 Setup configuration file parsing (YAML/TOML) in internal/config/config.go
- [x] T018 [P] Create configuration templates in configs/config.example.yaml

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Core Blockchain Event Indexing (Priority: P1) 🎯 MVP

**Goal**: Configure indexer to listen for specific Ethereum smart contract events and capture them in database

**Independent Test**: Deploy test smart contract, configure indexer to listen for its events, trigger events on test network, verify events captured in database

### Tests for User Story 1 (REQUIRED - TDD mandatory)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T019 [P] [US1] Unit test for Ethereum client connection in tests/unit/ethereum/client_test.go
- [ ] T020 [P] [US1] Unit test for event decoding logic in tests/unit/ethereum/decoder_test.go
- [ ] T021 [P] [US1] Integration test for contract monitoring in tests/integration/contract_monitor_test.go
- [ ] T022 [P] [US1] Contract test for monitor creation endpoint in tests/contract/monitors_create_test.go

### Implementation for User Story 1

- [ ] T023 [P] [US1] Create Ethereum client wrapper in internal/ethereum/client.go
- [ ] T024 [P] [US1] Create event decoder for smart contract ABIs in internal/ethereum/decoder.go
- [ ] T025 [US1] Implement ContractMonitor repository in internal/database/contract_monitor_repo.go
- [ ] T026 [US1] Implement IndexedEvent repository in internal/database/indexed_event_repo.go
- [ ] T027 [US1] Create block processor for scanning and indexing in internal/ethereum/processor.go
- [ ] T028 [US1] Implement reorg handler for blockchain reorganizations in internal/ethereum/reorg_handler.go
- [ ] T029 [US1] Create main indexer application in cmd/indexer/main.go
- [ ] T030 [US1] Implement monitor management service in internal/ethereum/monitor_service.go
- [ ] T031 [US1] Add error handling and retry logic for Ethereum node connections in internal/ethereum/error_handler.go

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Queryable Data API (Priority: P2)

**Goal**: Provide RESTful API for querying indexed blockchain events with various filters

**Independent Test**: Index test events, query them via API endpoints with filters (contract, date range, etc.), verify correct responses

### Tests for User Story 2 (REQUIRED - TDD mandatory)

- [ ] T032 [P] [US2] Unit test for event query service in tests/unit/api/query_service_test.go
- [ ] T033 [P] [US2] Contract test for events query endpoint in tests/contract/events_query_test.go
- [ ] T034 [P] [US2] Contract test for single event endpoint in tests/contract/event_get_test.go
- [ ] T035 [P] [US2] Integration test for API query flow in tests/integration/api_query_test.go

### Implementation for User Story 2

- [ ] T036 [P] [US2] Create event query service in internal/api/query_service.go
- [ ] T037 [US2] Implement events query handler in internal/api/handlers/events_handler.go
- [ ] T038 [US2] Implement single event handler in internal/api/handlers/event_handler.go
- [ ] T039 [US2] Create request validation for query parameters in internal/api/validation/events_validation.go
- [ ] T040 [US2] Implement pagination logic for large result sets in internal/api/pagination.go
- [ ] T041 [US2] Create API response formatting in internal/api/responses/events_response.go
- [ ] T042 [US2] Setup GoFiber router and middleware in internal/api/router.go
- [ ] T043 [US2] Create main API application in cmd/api/main.go
- [ ] T044 [US2] Add CORS and security middleware in internal/api/middleware/security.go

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Indexer Monitoring & Management (Priority: P3)

**Goal**: Provide health monitoring, statistics, and management endpoints for system operators

**Independent Test**: Check health endpoints return status info, verify performance metrics collected, test configuration updates without restart

### Tests for User Story 3 (REQUIRED - TDD mandatory)

- [ ] T045 [P] [US3] Unit test for health check service in tests/unit/monitoring/health_test.go
- [ ] T046 [P] [US3] Contract test for health endpoint in tests/contract/health_test.go
- [ ] T047 [P] [US3] Contract test for stats endpoint in tests/contract/stats_test.go
- [ ] T048 [P] [US3] Contract test for monitor update endpoint in tests/contract/monitor_update_test.go

### Implementation for User Story 3

- [ ] T049 [P] [US3] Create health check service in internal/monitoring/health_service.go
- [ ] T050 [US3] Implement health endpoint handler in internal/api/handlers/health_handler.go
- [ ] T051 [US3] Create statistics collection service in internal/monitoring/stats_service.go
- [ ] T052 [US3] Implement stats endpoint handler in internal/api/handlers/stats_handler.go
- [ ] T053 [US3] Create monitor update service in internal/ethereum/monitor_update_service.go
- [ ] T054 [US3] Implement monitor update handler in internal/api/handlers/monitor_update_handler.go
- [ ] T055 [US3] Add readiness and liveness probes in internal/monitoring/probes.go
- [ ] T056 [US3] Implement metrics collection for indexing performance in internal/monitoring/metrics.go
- [ ] T057 [US3] Create alerting logic for critical failures in internal/monitoring/alerts.go

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T058 [P] Documentation updates in docs/ directory
- [ ] T059 Code cleanup and refactoring across all packages
- [ ] T060 Performance optimization for database queries and indexing
- [ ] T061 [P] Additional unit tests for edge cases in tests/unit/
- [ ] T062 Security hardening (input validation, rate limiting) in internal/api/middleware/security_enhanced.go
- [ ] T063 Run quickstart.md validation to ensure all steps work
- [ ] T064 [P] Create example configurations for different networks in configs/examples/
- [ ] T065 Implement CLI tools for admin operations in cmd/cli/
- [ ] T066 [P] Add Prometheus metrics endpoint in internal/monitoring/prometheus.go
- [ ] T067 [P] Create deployment scripts for Docker and Kubernetes in scripts/deploy/

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Depends on US1 for data to query
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Depends on US1 for monitoring data, US2 for API infrastructure

### Within Each User Story

- Tests (REQUIRED) MUST be written and FAIL before implementation
- Database layer before services
- Services before handlers/endpoints
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models/repositories within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Unit test for Ethereum client connection in tests/unit/ethereum/client_test.go"
Task: "Unit test for event decoding logic in tests/unit/ethereum/decoder_test.go"
Task: "Integration test for contract monitoring in tests/integration/contract_monitor_test.go"
Task: "Contract test for monitor creation endpoint in tests/contract/monitors_create_test.go"

# Launch all core components for User Story 1 together:
Task: "Create Ethereum client wrapper in internal/ethereum/client.go"
Task: "Create event decoder for smart contract ABIs in internal/ethereum/decoder.go"
Task: "Implement ContractMonitor repository in internal/database/contract_monitor_repo.go"
Task: "Implement IndexedEvent repository in internal/database/indexed_event_repo.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (indexing core)
   - Developer B: User Story 2 (API layer)
   - Developer C: User Story 3 (monitoring)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing (TDD mandatory per constitution)
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence