# fraud-detection-system

Minimal fraud detection API project.

## Build & Run

To build the project from the repository root (recommended):

- Build a binary for the API (root-level entrypoint is provided):

```bash
go build -o bin/fraud-api ./...
# or build and run directly
go run ./...
```

- Alternatively build only the API command:

```bash
go build -o bin/api ./cmd/api
```

Note: If you get dependency errors, run:

```bash
go mod tidy
```

## Infrastructure

This repository contains Terraform and Docker helpers used during development and local testing.

- infra/terraform: Terraform configuration to provision cloud resources used by the project (e.g. networking, managed databases, object storage). Review `infra/terraform/*.tf` before applying.

- infra/docker:
  - floci-init: helper image used to bootstrap remote infrastructure configuration.
  - prometheus: example Prometheus configuration used for local monitoring.

## Services used

- PostgreSQL: persistent relational database. Connection is provided through environment variables documented in `.env.dist`.
- Redis: optional cache and ephemeral storage (e.g. sessions, rate limiting).
- Prometheus: metrics scraping for observability.
- OpenTelemetry/OTLP: tracing and metrics export.

## Environment

Copy `.env.dist` to `.env` and fill required values before running locally.

```bash
cp .env.dist .env
# edit .env
```

## Notes

This project exposes an HTTP API and is structured into `cmd/`, `internal/` and `pkg/` following Go project conventions. The root-level `main.go` is a convenience entrypoint so `go build` at the repository root will produce an executable that runs the API.