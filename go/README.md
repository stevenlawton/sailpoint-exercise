# Job Runner

A concurrent Go application that polls an external service for jobs, executes scripts against a target system, and posts results back to the service.

This implementation simulates a production environment using provided `jobs`, `target`, and `faker` packages, which generate fake data and remote-call delays.

---

## Features

* **Concurrent execution:** up to 10 jobs processed in parallel
* **Structured logging:** uses Go's `slog` with contextual job IDs and scripts
* **Timeout control:** each script has a 5 s execution limit via `context.WithTimeout`
* **Dependency injection:** external systems (`jobs`, `target`) mocked via interfaces for unit testing
* **Graceful shutdown:** honours context cancellation and waits for running jobs to complete
* **Comprehensive tests:** success, failure, timeout, concurrency limits, and adversarial error cases

---

## Project layout

```
go/
 ├─ cmd/job-runner/main.go         # Entry point
 ├─ internal/app/app.go            # Core logic
 ├─ internal/app/adapters_prod.go  # Real adapters to jobs/target
 ├─ internal/app/app_test.go       # Unit and adversarial tests
 ├─ internal/app/app_table_test.go # Table-driven tests
 ├─ internal/jobs/target/faker     # Provided simulation packages
```

---

## Running locally

```bash
cd go
go run ./cmd/job-runner
```

You will see structured logs like:

```text
{"time":"2025-11-01T12:30:45Z","level":"INFO","msg":"Job started","component":"job-runner","job_id":"123","script":"create_user"}
{"time":"2025-11-01T12:30:50Z","level":"ERROR","msg":"Execution failed","error":"execute script: context deadline exceeded","job_id":"123","script":"create_user"}
```

---

## Running tests

```bash
cd go
go test -v ./internal/app
```

Run with the race detector for extra safety:

```bash
go test -race ./internal/app
```

All tests should pass.

---

## Notes

* Default concurrency (`maxJobs`) and script timeout are set in `main.go`.
* Poll interval is ticker-based (1 s) for stable test timing.
* External packages (`jobs`, `target`, `faker`) are **not** modified.

---

# Design & Implementation Decisions

## Overview

The goal was to implement a simple, production-style job runner demonstrating concurrency control, structured logging, timeout handling, and testability.

---

## Concurrency

**Pattern:** semaphore + WaitGroup

* Used a buffered channel (`sem`) to limit concurrent goroutines to `maxJobs`.
* Each worker adds a token before start and releases it with `defer func() { <-sem }()`.
* A `sync.WaitGroup` ensures the runner waits for all current jobs before re-polling.

**Reasoning:**
This is the idiomatic Go approach — simple, memory-safe, and self-throttling without explicit thread pools.

---

## Timeout control

Each job gets its own `context.WithTimeout` using the configured `scriptTimeout` (5 s in main).
This prevents hung scripts from blocking progress and makes cancellation explicit.

---

## Logging

* Used `slog` for structured logs.
* Attached contextual fields (`job_id`, `script`) to each log entry.
* In `main.go`, the handler is configured for JSON output to simplify parsing by log systems.

---

## Dependency injection

Introduced two interfaces:

```go
type JobService interface {
	GetJobs(ctx context.Context) ([]Job, error)
	PostResult(ctx context.Context, jobID string, result Result) error
}

type TargetExecutor interface {
	Execute(ctx context.Context, name string, input []byte) ([]byte, error)
}
```

Real implementations wrap the provided `jobs` and `target` packages in `adapters_prod.go`.
Tests inject fakes to simulate success, timeouts, and errors deterministically.

**Benefit:** full unit test coverage without changing external packages.

---

## Testing strategy

* **Unit tests:** success, failure, timeout.
* **Adversarial tests:** concurrency limits, repeated network errors, cancellation.
* **Table tests:** multiple scenarios in one pass.
* **Race detection:** confirmed clean with `go test -race`.

All tests rely only on fakes and controlled timing — deterministic and fast.

---

## Polling and scheduling

A `time.Ticker` provides 1 s polling.
The first iteration runs immediately; subsequent cycles run on each tick.

**Alternatives considered:**

* Sleep loops (simpler but less responsive).
* Event-based queue (overkill for this demo).

---

## Error handling

All errors are wrapped with context (`fmt.Errorf("get jobs: %w", err)`) for clarity.
Jobs failing due to script errors or timeouts still post a result marked `Success=false`.

---

## Extensibility

If this were production-ready:

* Move configuration (timeouts, concurrency, intervals) to environment variables or flags.
* Add exponential backoff for transient errors.
* Expose Prometheus metrics (`jobs_succeeded`, `jobs_failed`).
* Add graceful drain logic for shutdown.

---

## Summary

This design:

* follows Go concurrency idioms,
* isolates dependencies cleanly,
* enforces deterministic job lifecycles,
* and demonstrates production-style resilience in a minimal, testable package.
