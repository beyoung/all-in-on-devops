#!/usr/bin/env bash
# Stop and clean up the observability demo stack
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_DIR="${SCRIPT_DIR}/../deploy/docker-compose"

echo "=== Observability Demo - Stopping ==="

cd "$COMPOSE_DIR"

# Stop all services
docker compose down

echo ""
echo "=== All services stopped ==="
echo ""

# Ask about volume cleanup
read -r -p "Remove persistent volumes (data will be lost)? [y/N] " response
if [[ "$response" =~ ^[Yy]$ ]]; then
    docker compose down -v
    echo "Volumes removed."
else
    echo "Volumes preserved."
fi
