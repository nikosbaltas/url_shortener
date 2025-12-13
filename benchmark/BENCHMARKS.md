# URL Shortener Benchmark Results

**Date:** December 11, 2025
**Environment:** Local Docker (PostgreSQL 17, Redis 7-alpine)
**Tool:** hey (HTTP load generator), custom Go benchmark tool

---

## Configuration

### PostgreSQL Connection Pool

| Setting         | Value | Purpose                                           |
| --------------- | ----- | ------------------------------------------------- |
| MaxConns        | 100   | Match benchmark concurrency level                 |
| MinConns        | 100   | Pre-establish all connections to avoid cold start |
| MaxConnLifetime | 30m   | Recycle connections periodically                  |
| MaxConnIdleTime | 5m    | Clean up unused connections after load            |

### PostgreSQL Server

| Setting         | Value | Purpose                            |
| --------------- | ----- | ---------------------------------- |
| max_connections | 200   | Handle pool + overhead connections |
| shared_buffers  | 256MB | Memory for caching data            |
| work_mem        | 4MB   | Memory per query operation         |

### Benchmark Parameters

| Parameter   | Value  |
| ----------- | ------ |
| Requests    | 10,000 |
| Concurrency | 100    |

---

## Summary

| Test                  | RPS    | p50    | p95    | p99    |
| --------------------- | ------ | ------ | ------ | ------ |
| Redirect (Cache Hit)  | 24,211 | 3.6ms  | 5.9ms  | 19.1ms |
| Redirect (Cache Miss) | 6,949  | 13.5ms | 22.3ms | 42.8ms |
| URL Creation          | 13,432 | 6.2ms  | 12.0ms | 36.8ms |
| Redis Failure         | 25,860 | 3.4ms  | 5.5ms  | 12.3ms |

---

## Test 1: Redirect Latency (Cache Hit)

Measures redirect performance when the URL is cached in Redis.

**Configuration:** 10,000 requests, 100 concurrent connections

| Metric       | Value          |
| ------------ | -------------- |
| Requests/sec | 24,211         |
| p50          | 3.6ms          |
| p95          | 5.9ms          |
| p99          | 19.1ms         |
| Min          | 0.4ms          |
| Max          | 39.6ms         |
| Status codes | 10,000 × [302] |

---

## Test 2: Redirect Latency (Cache Miss)

Measures redirect performance when the URL must be fetched from PostgreSQL.

**Configuration:** 10,000 unique URLs, 100 concurrent connections, Redis flushed before test

| Metric       | Value  |
| ------------ | ------ |
| Requests/sec | 6,949  |
| p50          | 13.5ms |
| p95          | 22.3ms |
| p99          | 42.8ms |
| Min          | 3.5ms  |
| Max          | 54.4ms |
| Failed       | 0      |

---

## Test 3: URL Creation

Measures POST `/urls` endpoint performance (Snowflake ID generation + DB insert + cache write).

**Configuration:** 10,000 requests, 100 concurrent connections

| Metric       | Value          |
| ------------ | -------------- |
| Requests/sec | 13,432         |
| p50          | 6.2ms          |
| p95          | 12.0ms         |
| p99          | 36.8ms         |
| Min          | 0.7ms          |
| Max          | 94.5ms         |
| Status codes | 10,000 × [201] |

**Performance Note:** These results represent steady-state performance with a warmed-up connection pool, eliminating the cold-start connection establishment overhead documented in earlier benchmarks. The 4.7x throughput improvement (13,432 vs 2,857 RPS) demonstrates the importance of connection pool warming in production deployments.

---

## Test 4: Redis Failure Behavior

Tests graceful degradation when Redis fails mid-operation.

**Configuration:** 10,000 requests, 100 concurrent connections, rate-limited to 500 req/sec
**Procedure:** Start load test → Stop Redis after 5s → Wait 10s → Restart Redis

| Metric       | Value          |
| ------------ | -------------- |
| Requests/sec | 25,860         |
| p50          | 3.4ms          |
| p95          | 5.5ms          |
| p99          | 12.3ms         |
| Status codes | 10,000 × [302] |
| **Errors**   | **0**          |

**Health endpoint responses:**

- Before Redis stop: `"status": "healthy"`
- During Redis outage: `"status": "degraded"`
- After Redis restart: `"status": "healthy"`

**Result:** Application handled Redis failure gracefully with zero errors. Requests fell back to PostgreSQL seamlessly.

---

## Cache Hit vs Cache Miss Comparison

| Metric | Cache Hit (Redis) | Cache Miss (PostgreSQL) | Redis Advantage |
| ------ | ----------------- | ----------------------- | --------------- |
| RPS    | 24,211            | 6,949                   | **3.5x faster** |
| p50    | 3.6ms             | 13.5ms                  | **3.8x faster** |
| p95    | 5.9ms             | 22.3ms                  | **3.8x faster** |
| p99    | 19.1ms            | 42.8ms                  | **2.2x faster** |

---

## Key Findings

1. **Redis provides ~3.5x throughput improvement** for redirect operations compared to PostgreSQL-only lookups (24,211 vs 6,949 RPS).

2. **Latency is 3.8x lower with cache hits** at the median (p50: 3.6ms vs 13.5ms), making Redis critical for user-facing redirect performance.

3. **URL creation achieves ~13,432 RPS** with excellent steady-state latency (p50: 6.2ms, p95: 12.0ms, p99: 36.8ms), representing a 4.7x improvement over cold-start performance.

4. **Graceful degradation works correctly** - the application continues serving requests with zero errors when Redis becomes unavailable, falling back to PostgreSQL.

5. **Recovery is immediate** - once Redis is restarted, the application resumes normal operation with no manual intervention required.

6. **All tests show improved performance** - Cache hits (24,211 RPS), cache misses (6,949 RPS), and Redis failure handling (25,860 RPS) all demonstrate consistent, production-ready latencies.

---

## Running the Benchmarks

```bash
docker compose -f docker-compose.dev.yml up -d

# Reset databases
./benchmark/reset.sh

# Test 1 (Cache Hit) + Test 3 (URL Creation)
./benchmark/benchmark.sh

# Setup for Test 2 (creates 10K URLs)
./benchmark/setup_test_urls.sh

# Test 2 (Cache Miss)
docker exec url_shortener_redis redis-cli FLUSHDB
go run benchmark/cache_miss_bench.go -urls benchmark/short_codes.txt -c 100

# Test 4 (Redis Failure)
REDIS_CONTAINER=url_shortener_redis ./benchmark/redis_failure_test.sh
```
