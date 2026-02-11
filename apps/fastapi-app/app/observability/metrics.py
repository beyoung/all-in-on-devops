from fastapi import FastAPI
from prometheus_fastapi_instrumentator import Instrumentator

_instrumentator = Instrumentator()


def instrument_metrics(app: FastAPI) -> None:
    """Attach metrics middleware. Must be called BEFORE app starts."""
    _instrumentator.instrument(app)


def expose_metrics(app: FastAPI) -> None:
    """Expose /metrics endpoint. Safe to call inside lifespan."""
    _instrumentator.expose(app, endpoint="/metrics")
