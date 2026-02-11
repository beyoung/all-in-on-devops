#!/usr/bin/env bash
# K3s environment setup and deployment script for macOS M1
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
K3S_DIR="${SCRIPT_DIR}/../deploy/k3s"
APPS_DIR="${SCRIPT_DIR}/../apps"

echo "=== K3s Observability Demo Setup ==="
echo ""

# Step 1: Check prerequisites
echo "--- Step 1: Checking prerequisites ---"
for cmd in colima kubectl helm docker; do
    if ! command -v "$cmd" &> /dev/null; then
        echo "  ❌ $cmd not found. Install with: brew install $cmd"
        exit 1
    fi
    echo "  ✅ $cmd found"
done

# Step 2: Start Colima with K3s
echo ""
echo "--- Step 2: Starting Colima with K3s ---"
if colima status 2>/dev/null | grep -q "Running"; then
    echo "  Colima already running"
else
    colima start --cpu 8 --memory 10 --disk 60 --kubernetes
    echo "  Colima started with K3s"
fi

# Step 3: Verify cluster
echo ""
echo "--- Step 3: Verifying cluster ---"
kubectl get nodes
echo ""

# Step 4: Create namespaces
echo "--- Step 4: Creating namespaces ---"
kubectl apply -f "${K3S_DIR}/namespace.yml"

# Step 5: Add Helm repos
echo ""
echo "--- Step 5: Adding Helm repositories ---"
helm repo add victoria-metrics https://victoriametrics.github.io/helm-charts 2>/dev/null || true
helm repo add bitnami https://charts.bitnami.com/bitnami 2>/dev/null || true
helm repo update

# Step 6: Install infrastructure
echo ""
echo "--- Step 6: Installing PostgreSQL ---"
helm upgrade --install postgres bitnami/postgresql \
    --namespace apps \
    --set auth.username=demo \
    --set auth.password=demo123 \
    --set auth.database=tasks_db \
    --set primary.resources.requests.memory=256Mi \
    --set primary.resources.limits.memory=1Gi \
    --wait --timeout 120s

echo ""
echo "--- Step 7: Installing Redis ---"
helm upgrade --install redis bitnami/redis \
    --namespace apps \
    --set architecture=standalone \
    --set auth.enabled=false \
    --set master.resources.requests.memory=64Mi \
    --set master.resources.limits.memory=256Mi \
    --wait --timeout 120s

# Step 8: Install VictoriaMetrics stack
echo ""
echo "--- Step 8: Installing VictoriaMetrics stack ---"
helm upgrade --install vm-stack victoria-metrics/victoria-metrics-k8s-stack \
    --namespace monitoring \
    --set "victoria-metrics-operator.enabled=true" \
    --set "vmsingle.enabled=true" \
    --set "vlsingle.enabled=true" \
    --set "grafana.enabled=true" \
    --wait --timeout 300s

# Step 9: Build and load application images
echo ""
echo "--- Step 9: Building application images ---"
docker build -t fastapi-app:latest "${APPS_DIR}/fastapi-app"
docker build -t fiber-app:latest "${APPS_DIR}/fiber-app"

# Load images into K3s (Colima uses docker runtime directly)
echo "  Images built and available in Colima's Docker"

# Step 10: Deploy applications
echo ""
echo "--- Step 10: Deploying applications ---"
kubectl apply -f "${K3S_DIR}/apps/"

# Step 11: Setup ingress
echo ""
echo "--- Step 11: Configuring ingress ---"
kubectl apply -f "${K3S_DIR}/ingress/"

# Get Colima IP for /etc/hosts
COLIMA_IP=$(colima ssh -- hostname -I 2>/dev/null | awk '{print $1}' || echo "127.0.0.1")

echo ""
echo "=== Deployment Complete ==="
echo ""
echo "Add these to /etc/hosts:"
echo "  ${COLIMA_IP} fastapi.local fiber.local grafana.local"
echo ""
echo "Services:"
echo "  FastAPI:  http://fastapi.local"
echo "  Fiber:    http://fiber.local"
echo "  Grafana:  http://grafana.local"
echo ""
echo "Or use port-forward:"
echo "  kubectl port-forward -n monitoring svc/vm-stack-grafana 3000:3000"
echo "  kubectl port-forward -n apps svc/fastapi-app 8000:8000"
echo "  kubectl port-forward -n apps svc/fiber-app 8080:8080"
echo ""
echo "Check status:"
echo "  kubectl get pods -A"
