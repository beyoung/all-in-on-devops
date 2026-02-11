from contextlib import asynccontextmanager
from typing import AsyncIterator

from fastapi import FastAPI

from app.cache import close_redis, create_redis
from app.config import OTLP_ENDPOINT, SERVICE_NAME
from app.db import close_pool, create_pool
from app.observability.logging import init_logging
from app.observability.metrics import expose_metrics, instrument_metrics
from app.observability.tracing import init_tracing
from app.routes.tasks import router as tasks_router


@asynccontextmanager
async def lifespan(application: FastAPI) -> AsyncIterator[None]:
    init_logging(SERVICE_NAME)
    init_tracing(application, SERVICE_NAME, OTLP_ENDPOINT)
    expose_metrics(application)
    await create_pool()
    await create_redis()
    yield
    await close_pool()
    await close_redis()


app = FastAPI(title="FastAPI Demo", lifespan=lifespan)
instrument_metrics(app)  # Attach middleware BEFORE app starts
app.include_router(tasks_router)


@app.get("/health")
async def health() -> dict:
    return {"status": "ok", "service": SERVICE_NAME}
