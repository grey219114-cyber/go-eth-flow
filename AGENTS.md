<!-- OPENSPEC:START -->
# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always open `@/openspec/AGENTS.md` when the request:
- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:
- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

Keep this managed block so 'openspec update' can refresh the instructions.

<!-- OPENSPEC:END -->

# Repository Guidelines

## Project Structure & Module Organization
The Go module lives under `ethereum-indexer`; entrypoints are in `cmd/indexer` and `cmd/api`, while reusable packages sit beneath `internal/` (config, database, ethereum client, REST handlers, monitoring, shared types). Environment-ready configs live in `configs/`, schema changes in `migrations/`, and operational scripts in `scripts/`. Contract/API specs live under `specs/`, Docker orchestration is provided by `Dockerfile` plus `docker-compose.yml`, and tests mirror runtime concerns in `tests/{unit,integration,contract}`.

## Build, Test, and Development Commands
Use the Makefile for all flows:
```
make deps           # download Go modules
make build          # compile API + indexer into bin/
make run-indexer    # run indexer with configs/config.yaml
make run-api        # run REST server alongside the indexer
make migrate-up     # apply Postgres migrations
make docker-up      # boot API, indexer, and Postgres via Compose
```
`make dev-indexer` and `make dev-api` start hot-reload loops if `air` is installed.

## Coding Style & Naming Conventions
The repo follows standard Go formatting (`go fmt ./...` or `make fmt`) which enforces tabs for indentation and organizes imports automatically. Run `make lint` (golangci-lint) before pushing; fix vet warnings with `make vet`. Exported types/functions adopt PascalCase, unexported members stay camelCase, and files should group domain logic under `internal/<domain>` to keep imports clean. Configuration structs map directly to keys in `configs/config.yaml`, so keep YAML keys lowercase with underscores.

## Testing Guidelines
Place table-driven unit tests in `tests/unit` and name functions `Test<Thing>` to play nicely with `go test`. Integration suites under `tests/integration` expect Docker services running (`docker-compose up -d`), while contract tests focus on API semantics in `tests/contract`. Run `make test` before opening a PR; for focused runs prefer `make test-unit`, `make test-integration`, or `make test-contract`. When fixing a bug, add a regression test beside the failing code path.

## Commit & Pull Request Guidelines
Current history uses short, imperative summaries (e.g., `Initial commit from Specify template`), so continue the style: `component: action`, 72-character subject, optional body detailing rationale and risks. Reference issues as `Refs #123`. PRs should describe the scenario, list commands run (build/test), include configuration changes, and attach API responses or screenshots when touching client-facing behavior.

## Security & Configuration Tips
Never commit secrets; keep `.env` or RPC keys out of git and rely on `configs/config.yaml` plus environment overrides. Validate RPC URLs and database credentials locally before deploying, and document any new config knobs inside `configs/` with sane defaults to prevent production desync.
