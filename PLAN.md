# 可观测 Web 项目 Demo — 实施规划

> 基于 `spec.md` 需求，本文档是完整的项目实施规划，覆盖架构设计、技术选型、目录结构、部署方案和分阶段实施计划。

---

## 1. 项目概览

| 项目 | 说明 |
|------|------|
| **目标** | 构建一个混合 Web 架构（Python + Go）的可观测性 Demo，覆盖 Metrics / Logs / Traces 三大支柱 |
| **运行环境** | MacBook Pro M1 16GB，单机运行 |
| **部署方案** | 方案一：Docker Compose（开发首选）；方案二：K3s（生产模拟） |

### 1.1 服务清单

| 服务 | 技术栈 | 用途 |
|------|--------|------|
| fastapi-app | Python / FastAPI | Web API 服务 A |
| fiber-app | Go / Fiber | Web API 服务 B |
| PostgreSQL | postgres:16-alpine | 持久化存储 |
| Redis | redis:7-alpine | 缓存 / KV 存储 |
| VictoriaMetrics | victoriametrics/victoria-metrics | 指标存储（Prometheus 兼容） |
| VictoriaLogs | victoriametrics/victoria-logs | 日志存储 |
| VictoriaTraces | victoriametrics/victoria-traces | 链路追踪存储（OTLP 兼容） |
| Vector | timberio/vector | 日志采集 & 转发 |
| Grafana | grafana/grafana | 可视化 UI |

---

## 2. 整体架构

```
                          ┌───────────────────────────────────────────────┐
                          │              Grafana  :3000                   │
                          │  (VictoriaMetrics / VictoriaLogs / Traces DS) │
                          └────────┬──────────────┬──────────────┬───────┘
                                   │              │              │
                          ┌────────▼───┐  ┌───────▼──────┐ ┌────▼──────────┐
                          │VictoriaMetrics│ │VictoriaLogs │ │VictoriaTraces │
                          │   :8428     │  │   :9428      │ │  :10428       │
                          └────────▲───┘  └───────▲──────┘ └────▲──────────┘
                                   │              │              │
                    scrape /metrics │      ES sink │        OTLP │
                          ┌────────┴───┐  ┌───────┴──────┐      │
                          │  vmagent   │  │   Vector     │      │
                          │ (内置scrape)│  │   :8686      │      │
                          └────────▲───┘  └───────▲──────┘      │
                                   │              │              │
              ┌──────────────────┬─┴──────────────┴──────────────┴──┐
              │                  │                                   │
     ┌────────▼────────┐ ┌──────▼────────┐                          │
     │  fastapi-app    │ │  fiber-app    │                          │
     │  Python :8000   │ │  Go    :8080  │                          │
     │  /metrics       │ │  /metrics     │                          │
     └────────┬────────┘ └──────┬────────┘                          │
              │                  │                                   │
     ┌────────▼──────────────────▼────────┐                         │
     │         共享数据层                   │                         │
     │  PostgreSQL :5432  │  Redis :6379  │                         │
     └────────────────────────────────────┘
```

### 2.1 数据流

| 数据类型 | 产生方 | 传输方式 | 存储方 |
|----------|--------|----------|--------|
| **Metrics** | fastapi-app, fiber-app 暴露 `/metrics` | VictoriaMetrics 主动 scrape (Prometheus 协议) | VictoriaMetrics |
| **Logs** | 应用 stdout JSON 日志 | Vector 采集 Docker/容器日志 → ES sink 写入 | VictoriaLogs |
| **Traces** | 应用 OTLP exporter | gRPC/HTTP 推送到 VictoriaTraces | VictoriaTraces |

---

## 3. 目录结构

```
devops/
├── spec.md                          # 原始需求
├── PLAN.md                          # 本规划文档
│
├── apps/
│   ├── fastapi-app/                 # Python FastAPI 服务
│   │   ├── Dockerfile
│   │   ├── pyproject.toml           # 或 requirements.txt
│   │   ├── app/
│   │   │   ├── main.py              # FastAPI 入口 + 中间件
│   │   │   ├── config.py            # 配置（环境变量）
│   │   │   ├── models.py            # Pydantic 模型
│   │   │   ├── db.py                # PostgreSQL 连接 (asyncpg)
│   │   │   ├── cache.py             # Redis 连接
│   │   │   ├── routes/
│   │   │   │   └── tasks.py         # CRUD 路由
│   │   │   ├── observability/
│   │   │   │   ├── tracing.py       # OTLP tracer 初始化
│   │   │   │   ├── metrics.py       # Prometheus instrumentator
│   │   │   │   └── logging.py       # structlog JSON 配置
│   │   │   └── __init__.py
│   │   └── tests/
│   │
│   └── fiber-app/                   # Go Fiber 服务
│       ├── Dockerfile
│       ├── go.mod
│       ├── go.sum
│       ├── main.go                  # Fiber 入口 + 中间件
│       ├── config/
│       │   └── config.go            # 环境变量配置
│       ├── handlers/
│       │   └── tasks.go             # CRUD handler
│       ├── models/
│       │   └── task.go              # Task 结构体
│       ├── store/
│       │   ├── postgres.go          # pgx 连接池
│       │   └── redis.go             # go-redis 客户端
│       └── observability/
│           ├── tracing.go           # OTLP tracer 初始化
│           ├── metrics.go           # Prometheus exporter
│           └── logging.go           # zerolog 配置
│
├── deploy/
│   ├── docker-compose/
│   │   ├── docker-compose.yml       # 完整编排
│   │   ├── .env                     # 环境变量
│   │   ├── vector/
│   │   │   └── vector.toml          # Vector 配置
│   │   ├── grafana/
│   │   │   └── provisioning/
│   │   │       ├── datasources/
│   │   │       │   └── all.yml      # 数据源自动配置
│   │   │       └── dashboards/
│   │   │           └── overview.json # 预置 Dashboard
│   │   ├── victoriametrics/
│   │   │   └── scrape.yml           # Prometheus scrape 配置
│   │   └── init-db/
│   │       └── init.sql             # PostgreSQL 初始化脚本
│   │
│   └── k3s/
│       ├── setup.sh                 # K3s 环境初始化脚本
│       ├── namespace.yml
│       ├── apps/
│       │   ├── fastapi-deploy.yml
│       │   └── fiber-deploy.yml
│       ├── infra/
│       │   ├── postgres.yml
│       │   └── redis.yml
│       ├── observability/
│       │   ├── vm-operator.yml      # VictoriaMetrics Operator
│       │   ├── vm-single.yml        # VMSingle CRD
│       │   ├── vl-single.yml        # VLSingle CRD
│       │   ├── vt-single.yml        # VTSingle CRD
│       │   ├── vm-service-scrape.yml
│       │   ├── vector.yml
│       │   └── grafana.yml
│       └── ingress/
│           └── traefik-routes.yml
│
├── scripts/
│   ├── start.sh                     # 一键启动 docker-compose
│   ├── stop.sh                      # 停止清理
│   ├── k3s-setup.sh                 # K3s 一键部署
│   └── seed-data.sh                 # 灌入测试数据，产生 traces
│
└── docs/
    └── grafana-screenshots/         # Dashboard 截图（可选）
```

---

## 4. 技术选型详情

### 4.1 FastAPI 服务依赖 (Python)

```txt
# Web
fastapi>=0.115.0
uvicorn[standard]>=0.32.0

# 数据库
asyncpg>=0.30.0                          # PostgreSQL async 驱动
redis>=5.0.0                             # Redis 客户端 (含 async 支持)

# 可观测 - Tracing
opentelemetry-api>=1.28.0
opentelemetry-sdk>=1.28.0
opentelemetry-instrumentation-fastapi>=0.49b0
opentelemetry-exporter-otlp-proto-grpc>=1.28.0
opentelemetry-instrumentation-asyncpg>=0.49b0
opentelemetry-instrumentation-redis>=0.49b0

# 可观测 - Metrics
prometheus-fastapi-instrumentator>=7.0.0

# 可观测 - Logging
structlog>=24.4.0
```

### 4.2 Fiber 服务依赖 (Go)

```txt
# Web
github.com/gofiber/fiber/v2

# 数据库
github.com/jackc/pgx/v5                  # PostgreSQL 驱动 (高性能)
github.com/redis/go-redis/v9             # Redis 客户端

# 可观测 - Tracing
go.opentelemetry.io/otel
go.opentelemetry.io/otel/sdk
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc
github.com/gofiber/contrib/otelfiber     # Fiber OTEL 中间件

# 可观测 - Metrics
github.com/ansrivas/fiberprometheus/v2   # Fiber Prometheus 中间件

# 可观测 - Logging
github.com/rs/zerolog                    # 零分配 JSON 日志
```

### 4.3 基础设施镜像

| 组件 | 镜像 | 端口 |
|------|------|------|
| PostgreSQL | `postgres:16-alpine` | 5432 |
| Redis | `redis:7-alpine` | 6379 |
| VictoriaMetrics | `victoriametrics/victoria-metrics:v1.135.0` | 8428 |
| VictoriaLogs | `victoriametrics/victoria-logs:v1.45.0` | 9428 |
| VictoriaTraces | `victoriametrics/victoria-traces:latest` | 10428 (HTTP/OTLP), 4317 (gRPC) |
| Vector | `timberio/vector:latest-alpine` | 8686 (API) |
| Grafana | `grafana/grafana:12.2.0` | 3000 |

---

## 5. 核心配置设计

### 5.1 VictoriaMetrics Scrape 配置

```yaml
# deploy/docker-compose/victoriametrics/scrape.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: "fastapi"
    static_configs:
      - targets: ["fastapi-app:8000"]
    metrics_path: "/metrics"

  - job_name: "fiber"
    static_configs:
      - targets: ["fiber-app:8080"]
    metrics_path: "/metrics"

  - job_name: "victoriametrics"
    static_configs:
      - targets: ["localhost:8428"]
```

### 5.2 Vector 日志采集配置

```toml
# deploy/docker-compose/vector/vector.toml

# 数据源：采集 Docker 容器日志
[sources.docker_logs]
type = "docker_logs"
include_containers = ["fastapi-app", "fiber-app"]

# 转换：解析 JSON 日志并添加元数据
[transforms.parse_logs]
type = "remap"
inputs = ["docker_logs"]
source = '''
  . = parse_json!(.message) ?? .
  .service = .container_name
  .timestamp = now()
'''

# 输出：写入 VictoriaLogs (Elasticsearch 兼容协议)
[sinks.victorialogs]
type = "elasticsearch"
inputs = ["parse_logs"]
endpoints = ["http://victorialogs:9428/insert/elasticsearch/"]
api_version = "v8"
compression = "gzip"
healthcheck.enabled = false

[sinks.victorialogs.query]
_msg_field = "message"
_time_field = "timestamp"
_stream_fields = "service,host"
```

### 5.3 Grafana 数据源自动配置

```yaml
# deploy/docker-compose/grafana/provisioning/datasources/all.yml
apiVersion: 1

datasources:
  - name: VictoriaMetrics
    type: prometheus
    access: proxy
    url: http://victoriametrics:8428
    isDefault: true

  - name: VictoriaLogs
    type: victoriametrics-logs-datasource
    access: proxy
    url: http://victorialogs:9428

  - name: VictoriaTraces
    type: jaeger
    access: proxy
    url: http://victoriatraces:10428/select/jaeger
```

### 5.4 VictoriaTraces OTLP 接收

应用通过 OTLP 协议推送 traces：

| 协议 | 地址 | 用途 |
|------|------|------|
| OTLP gRPC | `victoriatraces:4317` | Go / Python SDK 默认 |
| OTLP HTTP | `victoriatraces:10428/insert/opentelemetry/v1/traces` | 备选 |

---

## 6. Demo 业务设计

两个服务共享同一 PostgreSQL + Redis，操作同一 `tasks` 资源，展示跨服务链路追踪。

### 6.1 数据模型

```sql
-- init-db/init.sql
CREATE TABLE IF NOT EXISTS tasks (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    completed   BOOLEAN DEFAULT FALSE,
    created_by  VARCHAR(50) NOT NULL,  -- 'fastapi' 或 'fiber'，标识来源
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);
```

### 6.2 API 端点设计

**FastAPI (:8000)** — 主要负责写操作：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/tasks` | 创建任务 |
| PUT | `/api/tasks/{id}` | 更新任务 |
| DELETE | `/api/tasks/{id}` | 删除任务 |
| GET | `/api/tasks/{id}` | 查询单个任务（走 Redis 缓存） |
| GET | `/api/tasks` | 查询任务列表 |
| GET | `/health` | 健康检查 |
| GET | `/metrics` | Prometheus 指标 |

**Fiber (:8080)** — 主要负责读操作 + 跨服务调用：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/tasks` | 查询任务列表 |
| GET | `/api/tasks/{id}` | 查询单个任务（走 Redis 缓存） |
| POST | `/api/tasks/{id}/complete` | 标记完成（调用 FastAPI 的 PUT） |
| GET | `/api/stats` | 统计信息（聚合查询） |
| GET | `/health` | 健康检查 |
| GET | `/metrics` | Prometheus 指标 |

> `POST /api/tasks/{id}/complete` 会通过 HTTP 调用 FastAPI 的 `PUT /api/tasks/{id}`，形成跨服务 trace 链路。

---

## 7. 部署方案

### 7.1 方案一：Docker Compose

**Docker Compose 服务编排**：

```yaml
# deploy/docker-compose/docker-compose.yml
version: "3.8"

services:
  # ─── 基础设施 ───
  postgres:
    image: postgres:16-alpine
    ports: ["5432:5432"]
    environment:
      POSTGRES_USER: demo
      POSTGRES_PASSWORD: demo123
      POSTGRES_DB: tasks_db
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./init-db:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U demo"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
    volumes:
      - redisdata:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5

  # ─── 应用服务 ───
  fastapi-app:
    build: ../../apps/fastapi-app
    ports: ["8000:8000"]
    environment:
      DATABASE_URL: postgresql://demo:demo123@postgres:5432/tasks_db
      REDIS_URL: redis://redis:6379/0
      OTLP_ENDPOINT: http://victoriatraces:4317
      SERVICE_NAME: fastapi-app
    depends_on:
      postgres: { condition: service_healthy }
      redis: { condition: service_healthy }
    labels:
      - "logging=enabled"

  fiber-app:
    build: ../../apps/fiber-app
    ports: ["8080:8080"]
    environment:
      DATABASE_URL: postgresql://demo:demo123@postgres:5432/tasks_db
      REDIS_URL: redis://redis:6379/0
      OTLP_ENDPOINT: http://victoriatraces:4317
      FASTAPI_URL: http://fastapi-app:8000
      SERVICE_NAME: fiber-app
    depends_on:
      postgres: { condition: service_healthy }
      redis: { condition: service_healthy }
    labels:
      - "logging=enabled"

  # ─── 可观测 ───
  victoriametrics:
    image: victoriametrics/victoria-metrics:v1.135.0
    ports: ["8428:8428"]
    volumes:
      - vmdata:/storage
      - ./victoriametrics/scrape.yml:/etc/victoriametrics/scrape.yml
    command:
      - "--storageDataPath=/storage"
      - "--promscrape.config=/etc/victoriametrics/scrape.yml"
      - "--retentionPeriod=30d"
    restart: unless-stopped

  victorialogs:
    image: victoriametrics/victoria-logs:v1.45.0
    ports: ["9428:9428"]
    volumes:
      - vldata:/victoria-logs-data
    command:
      - "--storageDataPath=/victoria-logs-data"
      - "--retentionPeriod=30d"
    restart: unless-stopped

  victoriatraces:
    image: victoriametrics/victoria-traces:latest
    ports:
      - "10428:10428"   # HTTP API + OTLP HTTP
      - "4317:4317"     # OTLP gRPC
    volumes:
      - vtdata:/victoria-traces-data
    command:
      - "--storageDataPath=/victoria-traces-data"
    restart: unless-stopped

  vector:
    image: timberio/vector:latest-alpine
    volumes:
      - ./vector/vector.toml:/etc/vector/vector.toml:ro
      - /var/run/docker.sock:/var/run/docker.sock:ro
    depends_on:
      - victorialogs
    restart: unless-stopped

  grafana:
    image: grafana/grafana:12.2.0
    ports: ["3000:3000"]
    volumes:
      - grafanadata:/var/lib/grafana
      - ./grafana/provisioning:/etc/grafana/provisioning:ro
    environment:
      GF_INSTALL_PLUGINS: victoriametrics-metrics-datasource,victoriametrics-logs-datasource
      GF_SECURITY_ADMIN_USER: admin
      GF_SECURITY_ADMIN_PASSWORD: admin
    depends_on:
      - victoriametrics
      - victorialogs
      - victoriatraces
    restart: unless-stopped

volumes:
  pgdata:
  redisdata:
  vmdata:
  vldata:
  vtdata:
  grafanadata:
```

**启动命令**：

```bash
cd deploy/docker-compose
docker compose up -d --build
# 访问: Grafana http://localhost:3000 (admin/admin)
#       FastAPI http://localhost:8000/docs
#       Fiber   http://localhost:8080
```

### 7.2 方案二：K3s

**环境搭建** (macOS M1)：

```bash
# 安装 Colima (推荐，比 Multipass 网络更稳定)
brew install colima kubectl helm

# 启动 K3s 单节点 (分配 8 核 10G 内存)
colima start --cpu 8 --memory 10 --disk 60 --kubernetes --kubernetes-version v1.31.4+k3s1

# 验证
kubectl get nodes
```

**部署策略**：

| 组件 | 部署方式 | 说明 |
|------|----------|------|
| VictoriaMetrics 全家桶 | Helm Chart (`victoria-metrics-k8s-stack`) | 含 Operator, VMSingle, VLSingle, VTSingle, Grafana |
| PostgreSQL | Helm Chart (`bitnami/postgresql`) | 生产级配置 |
| Redis | Helm Chart (`bitnami/redis`) | 生产级配置 |
| FastAPI / Fiber | 原始 Manifests | 自定义 Deployment + Service |
| Vector | Helm Chart (`vector/vector`) | DaemonSet 模式 |
| Ingress | K3s 自带 Traefik | 无需额外安装 |

**Helm 安装命令**：

```bash
# 添加 Helm 仓库
helm repo add victoria-metrics https://victoriametrics.github.io/helm-charts
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update

# 创建命名空间
kubectl create namespace apps
kubectl create namespace monitoring

# 安装 VictoriaMetrics 全家桶
helm install vm-stack victoria-metrics/victoria-metrics-k8s-stack \
  --namespace monitoring \
  --set victoria-metrics-operator.enabled=true \
  --set vmsingle.enabled=true \
  --set vlsingle.enabled=true \
  --set vtsingle.enabled=true \
  --set grafana.enabled=true

# 安装基础设施
helm install postgres bitnami/postgresql --namespace apps \
  --set auth.username=demo \
  --set auth.password=demo123 \
  --set auth.database=tasks_db \
  --set primary.resources.limits.memory=1Gi

helm install redis bitnami/redis --namespace apps \
  --set architecture=standalone \
  --set auth.enabled=false \
  --set master.resources.limits.memory=256Mi

# 部署应用
kubectl apply -f k3s/apps/ -n apps
```

**K3s 资源规划** (16GB Mac, 留 6GB 给 macOS)：

| 组件 | CPU Request | Memory Request | Memory Limit |
|------|-------------|----------------|--------------|
| VictoriaMetrics | 500m | 512Mi | 1.5Gi |
| VictoriaLogs | 250m | 256Mi | 512Mi |
| VictoriaTraces | 250m | 256Mi | 512Mi |
| Grafana | 250m | 256Mi | 512Mi |
| PostgreSQL | 500m | 512Mi | 1Gi |
| Redis | 100m | 128Mi | 256Mi |
| FastAPI | 250m | 256Mi | 512Mi |
| Fiber | 250m | 128Mi | 256Mi |
| Vector | 250m | 128Mi | 256Mi |
| **合计** | **2.6 核** | **~2.4 Gi** | **~5.3 Gi** |

---

## 8. 可观测性仪表化方案

### 8.1 FastAPI 仪表化

```python
# app/observability/tracing.py
from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import OTLPSpanExporter
from opentelemetry.sdk.resources import Resource
from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor
from opentelemetry.instrumentation.asyncpg import AsyncPGInstrumentor
from opentelemetry.instrumentation.redis import RedisInstrumentor

def init_tracing(app, service_name: str, otlp_endpoint: str):
    resource = Resource.create({"service.name": service_name})
    exporter = OTLPSpanExporter(endpoint=otlp_endpoint, insecure=True)
    provider = TracerProvider(resource=resource)
    provider.add_span_processor(BatchSpanProcessor(exporter))
    trace.set_tracer_provider(provider)

    FastAPIInstrumentor.instrument_app(app)
    AsyncPGInstrumentor().instrument()
    RedisInstrumentor().instrument()
```

```python
# app/observability/metrics.py
from prometheus_fastapi_instrumentator import Instrumentator

def init_metrics(app):
    Instrumentator().instrument(app).expose(app, endpoint="/metrics")
```

```python
# app/observability/logging.py
import structlog
import logging

def init_logging(service_name: str):
    structlog.configure(
        processors=[
            structlog.processors.TimeStamper(fmt="iso"),
            structlog.processors.add_log_level,
            structlog.processors.JSONRenderer(),
        ],
        logger_factory=structlog.stdlib.LoggerFactory(),
    )
    # 统一 uvicorn 日志格式为 JSON
    logging.basicConfig(format="%(message)s", level=logging.INFO)
```

### 8.2 Fiber 仪表化

```go
// observability/tracing.go
package observability

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func InitTracer(ctx context.Context, serviceName, endpoint string) (*sdktrace.TracerProvider, error) {
    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint(endpoint),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, err
    }
    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String(serviceName),
        )),
    )
    otel.SetTracerProvider(tp)
    return tp, nil
}
```

```go
// observability/logging.go
package observability

import (
    "os"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func InitLogger(serviceName string) {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
    log.Logger = zerolog.New(os.Stdout).With().
        Timestamp().
        Str("service", serviceName).
        Logger()
}
```

```go
// main.go (关键片段)
import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/contrib/otelfiber"
    "github.com/ansrivas/fiberprometheus/v2"
)

func main() {
    app := fiber.New()

    // Tracing 中间件
    app.Use(otelfiber.Middleware())

    // Metrics 中间件 + /metrics 端点
    prometheus := fiberprometheus.New("fiber-app")
    prometheus.RegisterAt(app, "/metrics")
    app.Use(prometheus.Middleware)
}
```

---

## 9. 分阶段实施计划

### Phase 1: 基础骨架 (Day 1-2)

- [ ] 初始化项目目录结构
- [ ] 创建 FastAPI 基础项目 (main.py, 路由, 健康检查)
- [ ] 创建 Fiber 基础项目 (main.go, 路由, 健康检查)
- [ ] 编写 Dockerfile (多阶段构建)
- [ ] PostgreSQL 初始化 SQL
- [ ] 编写 docker-compose.yml (仅应用 + PG + Redis)
- [ ] 验证: 两个服务能启动，连接 PG/Redis，CRUD 正常

### Phase 2: CRUD 业务逻辑 (Day 3)

- [ ] FastAPI: 实现 tasks CRUD (asyncpg + redis 缓存)
- [ ] Fiber: 实现 tasks 读取 + 跨服务调用 FastAPI
- [ ] Redis 缓存策略 (读穿 + 写失效)
- [ ] 验证: 全部 API 端点正常，跨服务调用成功

### Phase 3: 可观测 - Metrics (Day 4)

- [ ] FastAPI: 集成 prometheus-fastapi-instrumentator
- [ ] Fiber: 集成 fiberprometheus
- [ ] 加入 VictoriaMetrics 服务到 docker-compose
- [ ] 配置 scrape.yml
- [ ] 验证: 访问 VictoriaMetrics UI (8428)，能看到指标

### Phase 4: 可观测 - Traces (Day 5)

- [ ] FastAPI: 集成 OpenTelemetry SDK + OTLP exporter
- [ ] Fiber: 集成 otelfiber + OTLP exporter
- [ ] 加入 VictoriaTraces 服务到 docker-compose
- [ ] 配置 Trace Context 在跨服务调用中传播
- [ ] 验证: 在 Grafana 中查看完整调用链 (Fiber → FastAPI → PG/Redis)

### Phase 5: 可观测 - Logs (Day 6)

- [ ] FastAPI: 集成 structlog JSON 日志
- [ ] Fiber: 集成 zerolog JSON 日志
- [ ] 加入 Vector + VictoriaLogs 到 docker-compose
- [ ] 配置 vector.toml (Docker 日志源 → VictoriaLogs sink)
- [ ] 日志中注入 trace_id 实现日志与链路关联
- [ ] 验证: 在 Grafana VictoriaLogs 数据源中查询日志

### Phase 6: Grafana 大盘 (Day 7)

- [ ] 配置 Grafana 数据源自动 provisioning
- [ ] 创建 Overview Dashboard (QPS, 延迟, 错误率)
- [ ] 创建 Service Map 面板 (Traces)
- [ ] 创建 Logs Explorer 面板
- [ ] 验证: Grafana 首页可看到全貌

### Phase 7: K3s 部署 (Day 8-9)

- [ ] 编写 K3s 环境初始化脚本 (Colima + Helm)
- [ ] 编写应用 K8s 部署清单 (Deployment + Service + ConfigMap)
- [ ] 使用 victoria-metrics-k8s-stack Helm Chart 部署可观测栈
- [ ] 配置 VMServiceScrape 自动发现
- [ ] Traefik Ingress 配置
- [ ] 验证: 全部服务在 K3s 上正常运行

### Phase 8: 完善与文档 (Day 10)

- [ ] 编写 seed-data.sh 测试数据脚本
- [ ] 一键启动 / 停止脚本
- [ ] README 使用说明
- [ ] 截图 Grafana 看板效果

---

## 10. M1 16GB 资源预估

### Docker Compose 方案

| 资源 | 预估占用 |
|------|----------|
| Docker Desktop / OrbStack | ~1-2 GB |
| 全部容器 (9 个) | ~4-5 GB |
| macOS 系统 | ~4-5 GB |
| **剩余可用** | **~4-6 GB** |
| 磁盘 (Volumes) | ~5-10 GB |

### K3s 方案 (Colima)

| 资源 | 预估占用 |
|------|----------|
| Colima VM (分配) | 10 GB |
| macOS 系统 | ~6 GB |
| 磁盘 (VM 镜像) | ~15-20 GB |

> ⚠️ 两套方案不建议同时运行。开发时使用 Docker Compose，K3s 用于验证生产部署。

---

## 11. 端口分配总览

| 端口 | 服务 | 用途 |
|------|------|------|
| 3000 | Grafana | Web UI |
| 5432 | PostgreSQL | 数据库 |
| 6379 | Redis | 缓存 |
| 8000 | FastAPI | HTTP API + /metrics |
| 8080 | Fiber | HTTP API + /metrics |
| 8428 | VictoriaMetrics | HTTP API + vmui |
| 9428 | VictoriaLogs | HTTP API |
| 10428 | VictoriaTraces | HTTP API + OTLP HTTP |
| 4317 | VictoriaTraces | OTLP gRPC |

---

## 12. 环境变量

```env
# deploy/docker-compose/.env
POSTGRES_USER=demo
POSTGRES_PASSWORD=demo123
POSTGRES_DB=tasks_db
DATABASE_URL=postgresql://demo:demo123@postgres:5432/tasks_db
REDIS_URL=redis://redis:6379/0
OTLP_ENDPOINT=victoriatraces:4317
GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=admin
```
