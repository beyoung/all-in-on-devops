import json
from typing import Optional

import redis.asyncio as aioredis

from app.config import REDIS_URL

_redis: Optional[aioredis.Redis] = None


async def create_redis() -> aioredis.Redis:
    global _redis
    _redis = aioredis.from_url(REDIS_URL, decode_responses=True)
    return _redis


def get_redis() -> aioredis.Redis:
    if _redis is None:
        raise RuntimeError("Redis client is not initialized")
    return _redis


async def close_redis() -> None:
    global _redis
    if _redis is not None:
        await _redis.close()
        _redis = None


async def cache_get(key: str) -> Optional[str]:
    r = get_redis()
    value = await r.get(key)
    if value is not None:
        return json.loads(value)
    return None


async def cache_set(key: str, value: object, ttl: int = 60) -> None:
    r = get_redis()
    await r.set(key, json.dumps(value, default=str), ex=ttl)


async def cache_delete(key: str) -> None:
    r = get_redis()
    await r.delete(key)
