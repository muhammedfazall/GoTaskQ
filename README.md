# GoTaskQ — Distributed Task Queue & Job Scheduler

> A production-grade background job processing system built in Go. Supports priority queues, retry with exponential backoff, cron scheduling, dead-letter queues, and real-time observability.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=flat)](https://gofiber.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![CI](https://github.com/yourusername/gotaskq/actions/workflows/ci.yml/badge.svg)](https://github.com/yourusername/gotaskq/actions)
[![Coverage](https://codecov.io/gh/yourusername/gotaskq/branch/main/graph/badge.svg)](https://codecov.io/gh/yourusername/gotaskq)


---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Quick Start](#quick-start)
- [API Reference](#api-reference)
- [Configuration](#configuration)
- [Performance](#performance)
- [Project Structure](#project-structure)
- [Running Tests](#running-tests)
- [Deployment](#deployment)

---

## Overview

GoTaskQ is a self-hosted task queue and job scheduler inspired by systems like Sidekiq and Celery — built entirely in Go. Clients submit jobs via a REST API; those jobs are stored in Redis priority queues and executed by a configurable pool of concurrent Go workers. Job state, history, and retry metadata are persisted in PostgreSQL.

**Built to demonstrate:**
- Go concurrency patterns (goroutines, channels, worker pools, graceful shutdown)
- Distributed systems reliability (retries, dead-letter queues, idempotency)
- Production observability (Prometheus metrics, structured logging, tracing)
- Clean architecture and testability in a real Go codebase

---

## Architecture

```
┌─────────────┐     POST /jobs      ┌──────────────────┐
│   Client    │ ──────────────────► │   REST API(Fiber)│
└─────────────┘                     └────────┬─────────┘
                                             │ enqueue
                                    ┌────────▼─────────┐
                                    │   Redis Broker   │
                                    │ (Priority Queue)│
                                    └────────┬─────────┘
                                             │ BRPOP
                              ┌──────────────▼──────────────┐
                              │         Worker Pool         │
                              │  ┌────┐ ┌────┐ ┌────┐       │
                              │  │ W1 │ │ W2 │ │ W3 │  ...  │
                              │  └──┬─┘ └──┬─┘ └──┬─┘       │
                              └─────┼──────┼──────┼─────────┘
                                    │      │      │
                              ┌─────▼──────▼──────▼─────────┐
                              │        PostgreSQL           │
                              │   (job state + history      │
                              └─────────────────────────────┘
                                             │
                              ┌──────────────▼──────────────┐
                              │   Prometheus + Grafana      │
                              │     (metrics + alerts)      │
                              └─────────────────────────────┘
```

**Data flow:**
1. Client sends `POST /jobs` with job type, payload, and priority
2. API validates and pushes the job onto a Redis sorted set (score = priority + timestamp)
3. Worker pool goroutines block on `BRPOP`; when a job is dequeued, a goroutine executes the registered handler
4. On success → job marked `completed` in PostgreSQL
5. On failure → retried with exponential backoff up to `max_retries`; then moved to Dead-Letter Queue
6. Scheduled jobs live in a Redis sorted set keyed by `run_at`; a scheduler goroutine polls and promotes ready jobs

---

## Features

| Feature | Description |
|---|---|
| **Priority Queues** | Three priority levels: `low`, `normal`, `high` |
| **Worker Pool** | Configurable concurrency with semaphore-based limiting |
| **Retry + Backoff** | Exponential backoff with configurable max retries per job type |
| **Dead-Letter Queue** | Failed jobs quarantined; manually retriable via API |
| **Scheduled Jobs** | `run_at` field for delayed one-time execution |
| **Cron Jobs** | Register recurring jobs with standard cron expressions |
| **Job Cancellation** | Cancel pending jobs via `DELETE /jobs/:id` |
| **Timeout Enforcement** | Per-job timeout via `context.WithTimeout` |
| **Prometheus Metrics** | Queue depth, throughput, latency histograms, error rates |
| **Structured Logging** | `zap`-based logging with request ID propagation |
| **Admin Dashboard** | Web UI for monitoring queue health at `/dashboard` |
| **OpenAPI Docs** | Swagger UI served at `/swagger` |
| **Graceful Shutdown** | Workers drain in-flight jobs before exit (configurable drain timeout) |

---

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose

### 1. Clone & start infrastructure

```bash
git clone https://github.com/yourusername/gotaskq.git
cd gotaskq
docker compose up -d   # starts Redis + PostgreSQL + Grafana
```

### 2. Run database migrations

```bash
make migrate-up
```

### 3. Start the API server

```bash
make run-api
# API available at http://localhost:8080
```

### 4. Start a worker process

```bash
make run-worker
# Worker connects to Redis and begins processing
```

### 5. Submit your first job

```bash
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -H "X-API-Key: dev-secret" \
  -d '{
    "type": "send_email",
    "payload": {"to": "user@example.com", "subject": "Hello"},
    "priority": "high"
  }'
```

**Response:**
```json
{
  "id": "01J8K3M2X5P4Q7R9V0N1",
  "status": "pending",
  "type": "send_email",
  "priority": "high",
  "created_at": "2025-03-18T10:00:00Z"
}
```

### 6. Check job status

```bash
curl http://localhost:8080/jobs/01J8K3M2X5P4Q7R9V0N1 \
  -H "X-API-Key: dev-secret"
```

---

## API Reference

Full OpenAPI spec: [`/docs/openapi.yaml`](./docs/openapi.yaml)  
Interactive Swagger UI: `http://localhost:8080/swagger`

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/jobs` | Enqueue a new job |
| `GET` | `/jobs/:id` | Get job status and metadata |
| `GET` | `/jobs` | List jobs with filters |
| `DELETE` | `/jobs/:id` | Cancel a pending job |
| `GET` | `/jobs/dead` | List dead-letter jobs |
| `POST` | `/jobs/dead/:id/retry` | Re-enqueue a dead job |
| `GET` | `/metrics` | Prometheus metrics endpoint |
| `GET` | `/health` | Health check |
| `GET` | `/dashboard` | Admin web UI |
| `GET` | `/swagger` | OpenAPI documentation |

### Enqueue a Job

```
POST /jobs
```

**Request body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `type` | string | ✅ | Registered handler name (e.g. `send_email`) |
| `payload` | object | ✅ | Arbitrary JSON passed to the handler |
| `priority` | string | — | `low` / `normal` (default) / `high` |
| `run_at` | string (ISO8601) | — | Schedule for future execution |
| `max_retries` | int | — | Override default retry count (default: 3) |
| `timeout_seconds` | int | — | Per-job execution timeout (default: 30) |

### List Jobs

```
GET /jobs?status=failed&type=send_email&page=1&limit=20
```

**Query parameters:** `status`, `type`, `created_after`, `created_before`, `page`, `limit`

### Job Status Values

| Status | Description |
|--------|-------------|
| `pending` | Queued in Redis, not yet picked up |
| `running` | Currently executing in a worker |
| `completed` | Successfully finished |
| `failed` | Handler returned an error (may be retried) |
| `retrying` | Waiting for next retry attempt |
| `dead` | Exhausted retries, moved to DLQ |
| `cancelled` | Cancelled by client before execution |
| `timed_out` | Exceeded timeout limit |

---

## Configuration

All configuration is via environment variables. See [`.env.example`](./.env.example).

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `DATABASE_URL` | — | PostgreSQL connection string |
| `REDIS_URL` | `redis://localhost:6379` | Redis connection URL |
| `WORKER_CONCURRENCY` | `10` | Number of worker goroutines |
| `WORKER_DRAIN_TIMEOUT` | `30s` | Graceful shutdown drain window |
| `API_KEY` | — | Static API key for auth |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `DEFAULT_MAX_RETRIES` | `3` | Default retry count for all jobs |
| `DEFAULT_JOB_TIMEOUT` | `30s` | Default per-job execution timeout |

---

## Performance

Load tested with [k6](https://k6.io) on a single Fly.io instance (1 CPU, 256MB RAM):

| Metric | Result |
|--------|--------|
| Throughput | ~1,200 jobs/sec (enqueue) |
| Processing rate | ~800 jobs/sec (10 workers) |
| P50 enqueue latency | 3ms |
| P95 enqueue latency | 11ms |
| P99 enqueue latency | 28ms |
| Memory under load | ~42MB |

> Test script: [`/tests/load/k6_scenario.js`](./tests/load/k6_scenario.js)

---

## Project Structure

```
gotaskq/
├── cmd/
│   ├── api/            # HTTP server entrypoint
│   └── worker/         # Standalone worker entrypoint
├── internal/
│   ├── api/            # Fiber handlers, routes, middleware
│   ├── broker/         # Redis queue — enqueue, dequeue, DLQ
│   ├── worker/         # Worker pool, concurrency, graceful shutdown
│   ├── scheduler/      # Delayed jobs, cron runner
│   ├── job/            # Job model, status enum, repository interface
│   ├── handler/        # Built-in job handlers (email, image, etc.)
│   └── metrics/        # Prometheus instrumentation
├── db/
│   └── migrations/     # SQL migration files
├── docs/
│   └── openapi.yaml    # OpenAPI 3.0 specification
├── tests/
│   ├── integration/    # testcontainers-go integration tests
│   └── load/           # k6 load test scripts
├── deploy/
│   ├── fly.toml
│   └── docker-compose.yml
├── .github/
│   └── workflows/
│       └── ci.yml
├── Dockerfile
├── Makefile
├── DESIGN.md
├── CONTRIBUTING.md
└── README.md
```

---

## Running Tests

```bash
# Unit tests
make test

# Unit tests with coverage report
make test-coverage

# Integration tests (requires Docker)
make test-integration

# All tests
make test-all
```

Coverage report is generated at `coverage.html`.

---

## Deployment

### Fly.io (Recommended)

```bash
# Install flyctl
curl -L https://fly.io/install.sh | sh

# Authenticate
fly auth login

# Deploy (first time)
fly launch

# Deploy (subsequent)
fly deploy

# Set secrets
fly secrets set DATABASE_URL="..." API_KEY="..."
```

### Docker

```bash
docker build -t gotaskq .
docker run -p 8080:8080 \
  -e DATABASE_URL="..." \
  -e REDIS_URL="..." \
  gotaskq
```

---

<!-- ## License

MIT — see [LICENSE](./LICENSE)

--- -->
  <!-- **🔗 Live Demo:** `https://gotaskq.fly.dev`  
  **📺 Demo Video:** [Watch on Loom](https://loom.com/yourlink)  
  **📖 API Docs:** `https://gotaskq.fly.dev/swagger` -->

*Built by Fazal as a portfolio project demonstrating Go concurrency, distributed systems, and production backend engineering.*
