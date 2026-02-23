# Recommendation API

A Recommendation API built with Go, PostgreSQL, and Redis. It provides single and batch content recommendations using a scoring algorithm based on popularity, genre preference, and recency.

## Architecture

- **Language:** Go 1.24
- **Database:** PostgreSQL 15
- **Cache:** Redis 7
- **Structure:** Layered Architecture (Handler -> Service -> Repository -> Model)
- **Concurrency:** Worker pool for batch processing

## Prerequisites

- Docker & Docker Compose
- `k6` (Optional: for load testing)

## Getting Started

### 1. Start the Environment

Run the following command to start the Go API, PostgreSQL, and Redis containers in the background:

```bash
docker compose up --build -d
```

_Wait a few seconds for PostgreSQL to initialize._

### 2. Seed the Database

The project includes a determinisic data seeder. Run it to populate the `users`, `contents`, and `user_watch_history` tables:

```bash
docker compose exec app ./seeder
```

_Note: If you run it locally outside of docker, you need to ensure `DB_URL` points to your local mapped postgres port._

### 3. API Usage

#### Get Recommendations for a Single User

Expected Latency: Simulated Model latency (50-150ms).
Supports Redis caching (5-15 min TTL).

```bash
curl http://localhost:8080/recommendations/1
```

#### Get Batch Recommendations

Processes multiple users concurrently using a Worker Pool.

```bash
curl -X POST http://localhost:8080/recommendations/batch \
     -H "Content-Type: application/json" \
     -d '{"user_ids": [1, 2, 3, 4, 5]}'
```

## Load Testing

The project includes a `k6` script to load test the API against our performance goals:

- Single: P95 < 300ms
- Batch: P95 < 800ms
- Error rate < 5%

To run the load test (requires `k6` installed on your machine):

```bash
k6 run scripts/load.js
```

## Environment Variables

The application uses `.env` files for configuration (can be overridden by Docker Compose).

- `DB_URL`: PostgreSQL connection string
- `REDIS_URL`: Redis address
- `PORT`: HTTP port
- `WORKER_POOL_SIZE`: (Optional) Adjust the number of goroutines processing batch requests. Default 10.
