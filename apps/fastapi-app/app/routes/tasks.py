from typing import List

import structlog
from fastapi import APIRouter, HTTPException
from opentelemetry import trace

from app.cache import cache_delete, cache_get, cache_set
from app.db import get_pool
from app.models import TaskCreate, TaskResponse, TaskUpdate

router = APIRouter(prefix="/api/tasks", tags=["tasks"])
logger = structlog.get_logger()
tracer = trace.get_tracer(__name__)


@router.post("/", response_model=TaskResponse, status_code=201)
async def create_task(task: TaskCreate) -> TaskResponse:
    pool = get_pool()
    with tracer.start_as_current_span("db.insert_task"):
        row = await pool.fetchrow(
            """
            INSERT INTO tasks (title, description, created_by)
            VALUES ($1, $2, $3)
            RETURNING id, title, description, completed, created_by, created_at, updated_at
            """,
            task.title,
            task.description,
            "fastapi",
        )
    await cache_delete("tasks:list")
    logger.info("task_created", task_id=row["id"], title=task.title)
    return TaskResponse(**dict(row))


@router.get("/", response_model=List[TaskResponse])
async def list_tasks() -> List[TaskResponse]:
    cached = await cache_get("tasks:list")
    if cached is not None:
        logger.debug("cache_hit", key="tasks:list")
        return [TaskResponse(**item) for item in cached]

    pool = get_pool()
    with tracer.start_as_current_span("db.select_tasks"):
        rows = await pool.fetch(
            "SELECT id, title, description, completed, created_by, created_at, updated_at FROM tasks ORDER BY created_at DESC"
        )

    tasks = [dict(row) for row in rows]
    await cache_set("tasks:list", tasks, ttl=30)
    logger.info("tasks_listed", count=len(tasks))
    return [TaskResponse(**t) for t in tasks]


@router.get("/{task_id}", response_model=TaskResponse)
async def get_task(task_id: int) -> TaskResponse:
    cache_key = f"tasks:{task_id}"
    cached = await cache_get(cache_key)
    if cached is not None:
        logger.debug("cache_hit", key=cache_key)
        return TaskResponse(**cached)

    pool = get_pool()
    with tracer.start_as_current_span("db.select_task"):
        row = await pool.fetchrow(
            "SELECT id, title, description, completed, created_by, created_at, updated_at FROM tasks WHERE id = $1",
            task_id,
        )
    if row is None:
        raise HTTPException(status_code=404, detail="Task not found")

    task_dict = dict(row)
    await cache_set(cache_key, task_dict, ttl=60)
    logger.info("task_fetched", task_id=task_id)
    return TaskResponse(**task_dict)


@router.put("/{task_id}", response_model=TaskResponse)
async def update_task(task_id: int, task: TaskUpdate) -> TaskResponse:
    pool = get_pool()

    with tracer.start_as_current_span("db.select_task_for_update"):
        existing = await pool.fetchrow("SELECT id FROM tasks WHERE id = $1", task_id)
    if existing is None:
        raise HTTPException(status_code=404, detail="Task not found")

    updates = []
    values = []
    idx = 1
    for field, value in task.model_dump(exclude_unset=True).items():
        updates.append(f"{field} = ${idx}")
        values.append(value)
        idx += 1

    if not updates:
        raise HTTPException(status_code=400, detail="No fields to update")

    updates.append(f"updated_at = NOW()")
    values.append(task_id)
    query = f"UPDATE tasks SET {', '.join(updates)} WHERE id = ${idx} RETURNING id, title, description, completed, created_by, created_at, updated_at"

    with tracer.start_as_current_span("db.update_task"):
        row = await pool.fetchrow(query, *values)

    await cache_delete(f"tasks:{task_id}")
    await cache_delete("tasks:list")
    logger.info("task_updated", task_id=task_id)
    return TaskResponse(**dict(row))


@router.delete("/{task_id}", status_code=204)
async def delete_task(task_id: int) -> None:
    pool = get_pool()
    with tracer.start_as_current_span("db.delete_task"):
        result = await pool.execute("DELETE FROM tasks WHERE id = $1", task_id)

    if result == "DELETE 0":
        raise HTTPException(status_code=404, detail="Task not found")

    await cache_delete(f"tasks:{task_id}")
    await cache_delete("tasks:list")
    logger.info("task_deleted", task_id=task_id)
