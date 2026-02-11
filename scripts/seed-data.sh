#!/usr/bin/env bash
# Generate test data and traffic to produce observability signals
set -euo pipefail

FASTAPI_URL="${FASTAPI_URL:-http://localhost:8000}"
FIBER_URL="${FIBER_URL:-http://localhost:8080}"

echo "=== Generating test data ==="
echo ""

# Create tasks via FastAPI
echo "--- Creating tasks via FastAPI ---"
for i in $(seq 1 10); do
    curl -sf -X POST "${FASTAPI_URL}/api/tasks" \
        -H "Content-Type: application/json" \
        -d "{\"title\": \"Task ${i} from seed script\", \"description\": \"Auto-generated task #${i} for observability demo\"}" \
        > /dev/null 2>&1 && echo "  Created task ${i}" || echo "  Failed to create task ${i}"
done

echo ""
echo "--- Reading tasks via Fiber ---"
# Read tasks via Fiber (generates read traces)
for i in $(seq 1 10); do
    curl -sf "${FIBER_URL}/api/tasks/${i}" > /dev/null 2>&1
done
echo "  Read 10 tasks via Fiber"

echo ""
echo "--- Completing tasks via Fiber (cross-service calls) ---"
# Complete some tasks via Fiber -> FastAPI (generates cross-service traces)
for i in 1 3 5 7; do
    curl -sf -X POST "${FIBER_URL}/api/tasks/${i}/complete" > /dev/null 2>&1 \
        && echo "  Completed task ${i} (Fiber -> FastAPI)" \
        || echo "  Failed to complete task ${i}"
done

echo ""
echo "--- Fetching stats ---"
stats=$(curl -sf "${FIBER_URL}/api/stats" 2>/dev/null)
if [ -n "$stats" ]; then
    echo "  Stats: ${stats}"
else
    echo "  Stats endpoint not available yet"
fi

echo ""
echo "--- Generating continuous traffic (30 seconds) ---"
end=$((SECONDS + 30))
count=0
while [ $SECONDS -lt $end ]; do
    # Mix of operations
    curl -sf "${FASTAPI_URL}/api/tasks" > /dev/null 2>&1
    curl -sf "${FIBER_URL}/api/tasks" > /dev/null 2>&1
    curl -sf "${FIBER_URL}/api/tasks/$((RANDOM % 10 + 1))" > /dev/null 2>&1
    curl -sf "${FASTAPI_URL}/api/tasks/$((RANDOM % 10 + 1))" > /dev/null 2>&1
    count=$((count + 4))
    sleep 0.2
done
echo "  Generated ${count} requests"

echo ""
echo "=== Test data generation complete ==="
echo "Check Grafana at http://localhost:3000 to see the results"
