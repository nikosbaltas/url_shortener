#!/bin/bash
set -e

# Reset database and cache before benchmarking

REDIS_CONTAINER="${REDIS_CONTAINER:-url_shortener_redis}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-url_shortener_db}"
POSTGRES_DB="${POSTGRES_DB:-urlshortener}"
POSTGRES_USER="${POSTGRES_USER:-postgres}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo "========================================"
echo "Reset Database & Cache"
echo "========================================"
echo ""

# Check containers are running
if ! docker ps --format '{{.Names}}' | grep -q "^${REDIS_CONTAINER}$"; then
    echo -e "${RED}Error: Redis container '$REDIS_CONTAINER' is not running${NC}"
    exit 1
fi

if ! docker ps --format '{{.Names}}' | grep -q "^${POSTGRES_CONTAINER}$"; then
    echo -e "${RED}Error: PostgreSQL container '$POSTGRES_CONTAINER' is not running${NC}"
    exit 1
fi

# Clear Redis
echo "Flushing Redis..."
docker exec "$REDIS_CONTAINER" redis-cli FLUSHDB > /dev/null
echo -e "${GREEN}Redis cleared.${NC}"

# Clear PostgreSQL
echo "Truncating short_urls table..."
docker exec "$POSTGRES_CONTAINER" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "TRUNCATE TABLE short_urls;" > /dev/null
echo -e "${GREEN}PostgreSQL cleared.${NC}"

# Clear previous results
RESULTS_DIR="$(dirname "$0")/results"
if [ -d "$RESULTS_DIR" ] && [ "$(ls -A "$RESULTS_DIR" 2>/dev/null)" ]; then
    echo "Clearing previous benchmark results..."
    rm -f "$RESULTS_DIR"/*.txt
    echo -e "${GREEN}Results cleared.${NC}"
fi

# Clear short codes file if exists
SHORT_CODES_FILE="$(dirname "$0")/short_codes.txt"
if [ -f "$SHORT_CODES_FILE" ]; then
    rm -f "$SHORT_CODES_FILE"
    echo -e "${GREEN}Short codes file cleared.${NC}"
fi

echo ""
echo -e "${GREEN}Reset complete. Ready for benchmarking.${NC}"
