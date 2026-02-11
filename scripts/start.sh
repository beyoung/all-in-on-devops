#!/usr/bin/env bash
# Start the observability demo stack
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_DIR="${SCRIPT_DIR}/../deploy/docker-compose"

echo "=== Observability Demo - Starting ==="
echo ""

# Build and start all services
cd "$COMPOSE_DIR"
docker compose up -d --build

echo ""
echo "=== Stack is starting up ==="
echo ""
echo "Services:"
echo "  FastAPI:          http://localhost:8000/docs"
echo "  Fiber:            http://localhost:8080/health"
echo "  Grafana:          http://localhost:3000  (admin/admin)"
echo "  VictoriaMetrics:  http://localhost:8428/vmui"
echo "  VictoriaLogs:     http://localhost:9428"
echo "  VictoriaTraces:   http://localhost:10428"
echo ""
echo "Waiting for services to be healthy..."
sleep 5

# Check health endpoints
echo ""
for svc in "FastAPI|http://localhost:8000/health" "Fiber|http://localhost:8080/health"; do
    name="${svc%%|*}"
    url="${svc##*|}"
    if curl -sf "$url" > /dev/null 2>&1; then
        echo "  ✅ $name is healthy"
    else
        echo "  ⏳ $name is still starting..."
    fi
done

echo ""
echo "Run 'docker compose -f ${COMPOSE_DIR}/docker-compose.yml logs -f' to follow logs"
echo "Run '${SCRIPT_DIR}/seed-data.sh' to generate test traffic"
