#!/bin/bash
set -e

# Redis Failure Behavior Test
# Tests graceful degradation when Redis fails mid-operation

API_URL="${API_URL:-http://localhost:8000}"
RESULTS_DIR="$(dirname "$0")/results"
REQUESTS="${REQUESTS:-10000}"
CONCURRENCY="${CONCURRENCY:-100}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo "========================================"
echo "Redis Failure Behavior Test"
echo "========================================"
echo "API URL: $API_URL"
echo "Requests: $REQUESTS"
echo "Concurrency: $CONCURRENCY"
echo "========================================"
echo ""

# Check for REDIS_CONTAINER
if [ -z "$REDIS_CONTAINER" ]; then
    echo -e "${YELLOW}REDIS_CONTAINER not set.${NC}"
    echo ""
    echo "Available containers with 'redis' in name:"
    docker ps --format '{{.Names}}' | grep -i redis || echo "  (none found)"
    echo ""
    read -p "Enter Redis container name: " REDIS_CONTAINER
    if [ -z "$REDIS_CONTAINER" ]; then
        echo "Error: Redis container name required"
        exit 1
    fi
fi

echo "Redis container: $REDIS_CONTAINER"
echo ""

# Check prerequisites
echo "Checking prerequisites..."

if ! command -v hey &> /dev/null; then
    echo -e "${RED}Error: 'hey' is not installed.${NC}"
    exit 1
fi

if ! curl -s "$API_URL/health" > /dev/null 2>&1; then
    echo -e "${RED}Error: API is not running at $API_URL${NC}"
    exit 1
fi

if ! docker ps --format '{{.Names}}' | grep -q "^${REDIS_CONTAINER}$"; then
    echo -e "${RED}Error: Redis container '$REDIS_CONTAINER' is not running${NC}"
    exit 1
fi

if ! command -v jq &> /dev/null; then
    echo -e "${RED}Error: 'jq' is not installed.${NC}"
    exit 1
fi

echo -e "${GREEN}All prerequisites met.${NC}"
echo ""

mkdir -p "$RESULTS_DIR"

# Create test URL
echo "Creating test URL..."
RESPONSE=$(curl -s -X POST "$API_URL/urls" \
    -H "Content-Type: application/json" \
    -d '{"long_url": "https://example.com/redis-failure-test"}')

SHORT_URL=$(echo "$RESPONSE" | jq -r '.short_url')
SHORT_CODE=$(basename "$SHORT_URL")
echo "Test short code: $SHORT_CODE"

# Warm cache
echo "Warming cache..."
curl -s -o /dev/null "$API_URL/$SHORT_CODE"

# Check initial health
echo ""
echo "Initial health check:"
curl -s "$API_URL/health" | jq .
echo ""

# Start load test in background
# Use -disable-redirects to measure only our API's 302 response time, not the target URL
# Use -q to rate limit requests so test runs long enough to observe Redis failure
echo "========================================"
echo "Starting load test..."
echo "========================================"
RESULTS_FILE="$RESULTS_DIR/test4_redis_failure.txt"
RATE_LIMIT="${RATE_LIMIT:-500}"  # 500 requests/sec to spread test over ~20 seconds
hey -n "$REQUESTS" -c "$CONCURRENCY" -q "$RATE_LIMIT" -disable-redirects "$API_URL/$SHORT_CODE" > "$RESULTS_FILE" 2>&1 &
HEY_PID=$!
echo "Load test PID: $HEY_PID"
echo "Rate limit: $RATE_LIMIT req/sec (test duration: ~$((REQUESTS / RATE_LIMIT)) seconds)"
echo ""

# Wait for load test to get going
echo "Waiting 5 seconds for load test to stabilize..."
sleep 5

# Check health before killing Redis
echo ""
echo "Health before Redis stop:"
curl -s "$API_URL/health" | jq .

# Kill Redis
echo ""
echo -e "${YELLOW}Stopping Redis container...${NC}"
REDIS_STOP_TIME=$(date +%s)
docker stop "$REDIS_CONTAINER" > /dev/null

# Check health during outage
sleep 2
echo ""
echo "Health during Redis outage:"
curl -s "$API_URL/health" | jq . || echo "Health check failed"

# Wait while Redis is down
echo ""
echo "Redis is down. Waiting 10 seconds to observe behavior..."
sleep 10

# Restart Redis
echo ""
echo -e "${GREEN}Restarting Redis container...${NC}"
docker start "$REDIS_CONTAINER" > /dev/null
REDIS_START_TIME=$(date +%s)

# Check health after restart
sleep 2
echo ""
echo "Health after Redis restart:"
curl -s "$API_URL/health" | jq .

# Wait for load test to complete
echo ""
echo "Waiting for load test to complete..."
wait $HEY_PID 2>/dev/null || true

REDIS_DOWN_DURATION=$((REDIS_START_TIME - REDIS_STOP_TIME))

echo ""
echo "========================================"
echo "Test Complete"
echo "========================================"
echo "Redis was down for: ${REDIS_DOWN_DURATION} seconds"
echo ""
echo "Load test results:"
echo "----------------------------------------"
cat "$RESULTS_FILE"
echo ""

# Extract key metrics
echo "========================================"
echo "Summary"
echo "========================================"

# Count status codes (macOS compatible grep)
STATUS_200=$(grep -o '\[200\][[:space:]]*[0-9]*' "$RESULTS_FILE" | grep -o '[0-9]*$' || echo "0")
STATUS_302=$(grep -o '\[302\][[:space:]]*[0-9]*' "$RESULTS_FILE" | grep -o '[0-9]*$' || echo "0")
STATUS_404=$(grep -o '\[404\][[:space:]]*[0-9]*' "$RESULTS_FILE" | grep -o '[0-9]*$' || echo "0")
STATUS_5XX=$(grep -o '\[5[0-9][0-9]\][[:space:]]*[0-9]*' "$RESULTS_FILE" | grep -o '[0-9]*$' | awk '{sum+=$1} END {print sum+0}')

echo "Status codes:"
echo "  302 (redirect): $STATUS_302"
echo "  200 (ok):       $STATUS_200"
echo "  404 (not found): $STATUS_404"
echo "  5xx (error):    $STATUS_5XX"
echo ""

if [ "$STATUS_404" != "0" ] && [ -n "$STATUS_404" ]; then
    echo -e "${RED}Warning: Got 404 responses. The test URL may have been deleted or expired.${NC}"
    echo "Make sure not to run reset.sh between creating the URL and running the test."
    echo ""
fi

if [ "$STATUS_5XX" == "0" ] || [ -z "$STATUS_5XX" ]; then
    echo -e "${GREEN}Result: Application handled Redis failure gracefully!${NC}"
    echo "No 5xx errors during Redis outage."
else
    echo -e "${RED}Result: Application returned errors during Redis outage.${NC}"
    echo "5xx errors: $STATUS_5XX"
fi

echo ""
echo "Full results saved to: $RESULTS_FILE"
