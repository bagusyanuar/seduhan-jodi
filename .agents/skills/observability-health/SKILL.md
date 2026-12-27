---
name: observability-health
description: >-
  Audit and extend production observability for the Go services: the platform's /healthz and
  /readyz probes, readiness dependency checks, and Prometheus metrics. Use when changing health
  probes, adding a readiness dependency, or adding metrics.
---

# Observability & Health Probes Playbook

This skill establishes standards for application health checks (Kubernetes / Docker probes), dependency verification, and metrics instrumentation.

---

## 1. Health Probe Architecture

The probes are part of the platform, not of each module: `platform.NewApp` registers them (contract `docs/architecture/platform.md` section 9.1, code `packages/go-core/platform/health.go`). Use these paths, never `/health/live` or `/health/ready`.

| Endpoint | Probe Type | Purpose | Failure Consequence |
|---|---|---|---|
| `GET /healthz` | **Liveness Probe** | Always 200 while the process runs; touches no dependency. | Orchestrator restarts the container. |
| `GET /readyz` | **Readiness Probe** | 200 when `database.Ping` succeeds within 2 s, 503 otherwise. | Orchestrator stops routing traffic to this instance until ready. |

Both live outside `/api/v1`, need no auth, and answer with the `pkg/response` envelope:
- `/healthz`: `200`, data `{"status": "alive"}`.
- `/readyz` ok: `200`, data `{"status": "ready"}`.
- `/readyz` failing: `503`, error code `NOT_READY`, message `database unavailable`; the cause is logged at warn with `request_id`, never the DSN.

---

## 2. Working With the Probes

- **System apps and modules do not register health routes.** `apps/<system>-api` gets them from `platform.NewApp`; modules mount routes only on `app.API`.
- **Adding a dependency to readiness** (for example a cache or an external service that the API cannot serve without): change `readyzHandler` in `platform/health.go` and the contract section 9.1 in the same PR, keep every check under the 2 s budget, and keep `/healthz` dependency-free. A dependency the API can work without (degraded mode) does not belong in readiness.
- **Worker processes** (`cmd/worker`) have no HTTP server today; their liveness is the process itself. Add a probe only together with a hosting decision.
- **Tests:** follow `platform/app_test.go` (`app.HTTP.Test` requests; readiness with a real database as an integration test, and with a closed pool for 503).

---

## 3. Prometheus Metrics Instrumentation

Expose standard Prometheus metrics for Grafana dashboards:

### 3.1 Metric Types to Track
1. **Request Counter**: Total HTTP requests partitioned by status, method, and route:
   `http_requests_total{method="POST", path="/api/v1/users", status="201"}`
2. **Request Latency**: Duration histogram to compute p50, p95, and p99 latencies:
   `http_request_duration_seconds_bucket{method="GET", path="/api/v1/users", le="0.1"}`
3. **Database Connection Pool Metrics**: Open, idle, and in-use connections from `sqlDB.Stats()`.

### 3.2 Metrics Endpoint Route
Not built yet, and no metrics library is chosen. When it is added: mount it at `/metrics` through `platform.NewApp` (not per system app), keep it reachable only internally or behind network policies in production, pick a library that supports Fiber v3 (check before adding the dependency), and record the choice in the contract section 9.1.

---

## 4. Observability Checklist

- [ ] Are the probes the platform's `/healthz` and `/readyz` (no extra health routes in system apps or modules)?
- [ ] Is `/healthz` fast and independent of external dependencies?
- [ ] Does `/readyz` check only what the API cannot serve without, within the 2-second budget?
- [ ] Does a failed readiness check return `503` with code `NOT_READY` and log the cause at warn?
- [ ] Are sensitive connection strings or credentials excluded from health output?
- [ ] Is `/metrics` restricted from public external internet access in production?
