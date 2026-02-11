#!/usr/bin/env bash
# Hard reset the environment: stop containers and DELETE ALL DATA VOLUMES
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_DIR="${SCRIPT_DIR}/../deploy/docker-compose"

echo "⚠️  DANGER ZONE ⚠️"
echo "This will stop all services and PERMANENTLY DELETE all data volumes (DB, Metrics, Logs, Grafana configs)."
echo "Use this to fix provisioning issues or start fresh."
echo ""
read -r -p "Are you sure you want to reset? [y/N] " response
if [[ ! "$response" =~ ^[Yy]$ ]]; then
    echo "Aborted."
    exit 0
fi

echo ""
echo "=== Resetting Environment ==="
cd "$COMPOSE_DIR"
docker compose down -v --remove-orphans

echo ""
echo "=== Environment Reset Complete ==="
echo "Run ./start.sh to restart with fresh volumes."
