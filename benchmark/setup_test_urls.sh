#!/bin/bash
set -e

# Creates 10,000 unique short URLs for cache miss testing
# Outputs short codes to short_codes.txt

API_URL="${API_URL:-http://localhost:8000}"
OUTPUT_FILE="$(dirname "$0")/short_codes.txt"
NUM_URLS="${NUM_URLS:-10000}"
PARALLEL="${PARALLEL:-50}"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo "========================================"
echo "Setup Test URLs for Cache Miss Benchmark"
echo "========================================"
echo "API URL: $API_URL"
echo "URLs to create: $NUM_URLS"
echo "Parallel requests: $PARALLEL"
echo "Output file: $OUTPUT_FILE"
echo "========================================"
echo ""

# Check if API is running
if ! curl -s "$API_URL/health" > /dev/null 2>&1; then
    echo "Error: API is not running at $API_URL"
    exit 1
fi

# Check for jq
if ! command -v jq &> /dev/null; then
    echo "Error: 'jq' is not installed. Install with: brew install jq"
    exit 1
fi

# Clear output file
> "$OUTPUT_FILE"

echo "Creating $NUM_URLS URLs..."
START_TIME=$(date +%s)

# Function to create a single URL
create_url() {
    local i=$1
    local response
    response=$(curl -s -X POST "$API_URL/urls" \
        -H "Content-Type: application/json" \
        -d "{\"long_url\": \"https://example.com/cache-miss-test/$i\"}")

    local short_url
    short_url=$(echo "$response" | jq -r '.short_url')

    if [ "$short_url" != "null" ] && [ -n "$short_url" ]; then
        basename "$short_url"
    fi
}

export -f create_url
export API_URL

# Generate sequence and create URLs in parallel
seq 1 "$NUM_URLS" | xargs -P "$PARALLEL" -I {} bash -c 'create_url "$@"' _ {} >> "$OUTPUT_FILE"

END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))

# Count actual URLs created
ACTUAL_COUNT=$(wc -l < "$OUTPUT_FILE" | tr -d ' ')

echo ""
echo "========================================"
echo -e "${GREEN}Complete!${NC}"
echo "========================================"
echo "URLs created: $ACTUAL_COUNT"
echo "Duration: ${DURATION}s"
echo "Output file: $OUTPUT_FILE"
echo ""
echo -e "${YELLOW}Next steps:${NC}"
echo "1. Flush Redis: redis-cli FLUSHDB"
echo "2. Run benchmark: go run benchmark/cache_miss_bench.go -urls benchmark/short_codes.txt -c 100"
