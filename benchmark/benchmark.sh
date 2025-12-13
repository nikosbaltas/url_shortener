#!/bin/bash
set -e

# URL Shortener Benchmark Script
# Runs Test 1 (Cache Hit) and Test 3 (URL Creation)

API_URL="${API_URL:-http://localhost:8000}"
RESULTS_DIR="$(dirname "$0")/results"
REQUESTS="${REQUESTS:-10000}"
CONCURRENCY="${CONCURRENCY:-100}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "========================================"
echo "URL Shortener Benchmark"
echo "========================================"
echo "API URL: $API_URL"
echo "Requests: $REQUESTS"
echo "Concurrency: $CONCURRENCY"
echo "Results: $RESULTS_DIR"
echo "========================================"
echo ""

# Check prerequisites
echo "Checking prerequisites..."

# Check if hey is installed
if ! command -v hey &> /dev/null; then
    echo -e "${RED}Error: 'hey' is not installed.${NC}"
    echo "Install with: brew install hey"
    exit 1
fi

# Check if API is running
if ! curl -s "$API_URL/health" > /dev/null 2>&1; then
    echo -e "${RED}Error: API is not running at $API_URL${NC}"
    exit 1
fi

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo -e "${RED}Error: 'jq' is not installed.${NC}"
    echo "Install with: brew install jq"
    exit 1
fi

echo -e "${GREEN}All prerequisites met.${NC}"
echo ""

# Create results directory
mkdir -p "$RESULTS_DIR"

# ============================================
# Test 1: Redirect Latency (Cache Hit)
# ============================================
echo "========================================"
echo "Test 1: Redirect Latency (Cache Hit)"
echo "========================================"

# Create test URL
echo "Creating test URL..."
RESPONSE=$(curl -s -X POST "$API_URL/urls" \
    -H "Content-Type: application/json" \
    -d '{"long_url": "https://example.com/benchmark-cache-hit-test"}')

SHORT_URL=$(echo "$RESPONSE" | jq -r '.short_url')
if [ "$SHORT_URL" == "null" ] || [ -z "$SHORT_URL" ]; then
    echo -e "${RED}Error: Failed to create test URL${NC}"
    echo "Response: $RESPONSE"
    exit 1
fi

SHORT_CODE=$(basename "$SHORT_URL")
echo "Test short code: $SHORT_CODE"

# Warm cache with one request
echo "Warming cache..."
curl -s -o /dev/null "$API_URL/$SHORT_CODE"

echo ""
echo "Running cache hit benchmark..."
# Use -disable-redirects to measure only our API's 302 response time, not the target URL
hey -n "$REQUESTS" -c "$CONCURRENCY" -disable-redirects "$API_URL/$SHORT_CODE" | tee "$RESULTS_DIR/test1_cache_hit.txt"

echo ""
echo -e "${GREEN}Test 1 complete. Results saved to $RESULTS_DIR/test1_cache_hit.txt${NC}"
echo ""

# ============================================
# Test 3: URL Creation
# ============================================
echo "========================================"
echo "Test 3: URL Creation"
echo "========================================"

echo "Running URL creation benchmark..."
hey -n "$REQUESTS" -c "$CONCURRENCY" -m POST \
    -H "Content-Type: application/json" \
    -d '{"long_url": "https://example.com/benchmark-create-test"}' \
    "$API_URL/urls" | tee "$RESULTS_DIR/test3_url_creation.txt"

echo ""
echo -e "${GREEN}Test 3 complete. Results saved to $RESULTS_DIR/test3_url_creation.txt${NC}"
echo ""

# ============================================
# Summary
# ============================================
echo "========================================"
echo "Benchmark Complete"
echo "========================================"
echo ""
echo "Results saved to:"
echo "  - $RESULTS_DIR/test1_cache_hit.txt"
echo "  - $RESULTS_DIR/test3_url_creation.txt"
echo ""
echo -e "${YELLOW}For Test 2 (Cache Miss), run:${NC}"
echo "  ./benchmark/setup_test_urls.sh"
echo "  redis-cli FLUSHDB"
echo "  go run benchmark/cache_miss_bench.go -urls benchmark/short_codes.txt -c 100"
echo ""
echo -e "${YELLOW}For Test 4 (Redis Failure), run:${NC}"
echo "  REDIS_CONTAINER=<name> ./benchmark/redis_failure_test.sh"
