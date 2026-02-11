import os


DATABASE_URL: str = os.getenv(
    "DATABASE_URL", "postgresql://demo:demo123@postgres:5432/tasks_db"
)
REDIS_URL: str = os.getenv("REDIS_URL", "redis://redis:6379/0")
OTLP_ENDPOINT: str = os.getenv("OTLP_ENDPOINT", "localhost:4317")
SERVICE_NAME: str = os.getenv("SERVICE_NAME", "fastapi-app")
