# Unique ID Generator System

A production-grade distributed microservices system that generates **millions of unique IDs per second** using Twitter's Snowflake algorithm — with full observability, load testing, and zero database coordination.

```
curl -X POST http://localhost:8000/api/payment/ \
  -H "Content-Type: application/json" \
  -d '{"amount": "99.99"}'

→ {"payment_id": "311967525447405568", "amount": "99.99", "status": "pending"}
```

Every ID is unique. Every ID is sortable by time. No database sequence. No UUID collisions.

---

## Architecture

```
                        ┌─────────────────────┐
       curl / k6        │                     │
  ──────────────────────▶  Django REST API     │  :8000
                        │  (payment-service)  │
                        └──────────┬──────────┘
                                   │ gRPC + TLS
                        ┌──────────▼──────────┐
                        │   Go gRPC Server    │  :50051
                        │   (id-service)      │  :9091 metrics
                        │   Snowflake IDs     │
                        └─────────────────────┘
                                   │
              ┌────────────────────┼────────────────────┐
              │                                         │
   ┌──────────▼──────────┐              ┌───────────────▼──────────┐
   │     Prometheus      │  scrapes     │        Grafana           │
   │  metrics collector  │◀─────────────│   live dashboard         │
   │       :9090         │  every 5s   │       :3000              │
   └─────────────────────┘              └──────────────────────────┘
```

---

## Tech Stack

| Layer | Technology | Why |
|-------|-----------|-----|
| ID Generation | **Go 1.24** | Compiled, low-latency, goroutine-safe |
| Communication | **gRPC + Protobuf** | 5-10x faster than REST/JSON, typed contract |
| Transport Security | **TLS (self-signed)** | Encrypted service-to-service communication |
| REST API | **Django 5 + DRF** | Familiar Python interface for consumers |
| WSGI Server | **Gunicorn (4w × 2t)** | Production-grade, concurrent request handling |
| Metrics | **Prometheus** | Pull-based metrics, 5s scrape interval |
| Dashboards | **Grafana** | Auto-provisioned, real-time graphs |
| Load Testing | **k6** | 1000 concurrent users, p95 < 500ms |
| E2E Testing | **Playwright** | Browser-level API testing |
| Orchestration | **Docker Compose** | One command brings up the entire system |

---

## What makes this production-grade

**Snowflake IDs — not UUIDs**
- 64-bit integer: `311967525447405568`
- Sortable by creation time (no `ORDER BY created_at` needed)
- 4096 unique IDs per millisecond per machine
- Zero coordination — multiple servers never clash

**gRPC over REST for internal calls**
- Binary Protobuf serialization (not JSON strings)
- Strict typed contract via `.proto` file
- Generated client/server code for both Go and Python
- TLS-encrypted channel between services

**Real observability, not just logging**
- Prometheus counters: `id_service_requests_total`, `payment_requests_total`
- Prometheus histograms: p50/p95/p99 latency tracked automatically
- Grafana dashboard auto-provisions on startup (no manual setup)
- All dashboards stored as code in `grafana/provisioning/`

**Proven under load**
- k6 load test: 1000 concurrent users, 5-minute ramp
- **338 req/sec** sustained on local Docker
- p95 latency: **175ms** under 50 VUs
- Error rate: **0.00%**

---

## Quickstart

**Prerequisites:** Docker, Docker Compose

```bash
git clone https://github.com/yourusername/unique-id-generator
cd unique-id-generator
docker compose up --build
```

That's it. All 4 services start automatically.

| Service | URL |
|---------|-----|
| REST API | http://localhost:8000/api/payment/ |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 (admin/admin) |
| Go Metrics | http://localhost:9091/metrics |

---

## Try it

**Create a payment:**
```bash
curl -X POST http://localhost:8000/api/payment/ \
  -H "Content-Type: application/json" \
  -d '{"amount": "99.99", "currency": "USD"}'
```

**Create 5 more — every ID is unique and incrementing:**
```bash
for i in $(seq 1 5); do
  curl -s -X POST http://localhost:8000/api/payment/ \
    -H "Content-Type: application/json" \
    -d '{"amount": "10.00"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['payment_id'])"
done
```

**Run the load test (watch Grafana spike in real time):**
```bash
k6 run load-test/load_test.js
```

**Run E2E tests:**
```bash
cd e2e && npx playwright test
```

---

## Project Structure

```
├── id-service/               Go gRPC server
│   ├── proto/id.proto        Service contract (source of truth)
│   ├── snowflake/            Snowflake ID algorithm
│   ├── idpb/                 Generated protobuf code
│   ├── certs/                TLS certificates
│   └── main.go               Server + metrics + health check + graceful shutdown
│
├── payment-service/          Django REST API
│   ├── payments/
│   │   ├── grpc_client.py    Connection-pooled gRPC client
│   │   ├── views.py          POST /api/payment/
│   │   ├── models.py         Payment model (SQLite)
│   │   └── metrics.py        Prometheus instrumentation
│   └── proto/                id.proto copy + generated Python stubs
│
├── grafana/provisioning/     Auto-loaded dashboards and datasources
├── load-test/load_test.js    k6 — 1000 VU ramp test
├── e2e/tests/                Playwright API tests
├── docker-compose.yml        Full stack in one file
└── prometheus.yml            Scrape config
```

---

## How a request flows

```
POST /api/payment/
  → Django validates input
  → grpc_client.py opens TLS channel to id-service:50051
  → Go GenerateID() acquires mutex, computes Snowflake ID
  → Returns binary-encoded response via gRPC
  → Django saves Payment(payment_id=...) to SQLite
  → Returns 201 JSON to caller
  → Prometheus records latency histogram + request counter
  → Grafana shows updated graph 5 seconds later
```

---

## Grafana Dashboard

6 auto-provisioned panels:

- ID Service — Requests/sec
- Payment Service — Requests/sec
- ID Service — p95 Latency
- Payment Errors/sec
- Total IDs Generated (stat)
- Total Payments Created (stat)

All panels update every 5 seconds. No manual setup required.

---

## Load Test Results

```
k6 — 50 VUs × 30 seconds

✓ p(95) < 500ms   →  175ms
✓ error rate < 1%  →  0.00%
✓ status is 201    →  100%

Throughput: 338 req/sec
Total requests: 10,254
```

---

## License

MIT
