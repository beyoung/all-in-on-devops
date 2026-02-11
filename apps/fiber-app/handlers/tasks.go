package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/demo/fiber-app/models"
	"github.com/demo/fiber-app/store"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// TaskHandler handles task-related HTTP requests.
type TaskHandler struct {
	pg         *store.PostgresStore
	redis      *store.RedisStore
	fastapiURL string
	logger     zerolog.Logger
	httpClient *http.Client
}

// NewTaskHandler creates a new TaskHandler with all dependencies.
func NewTaskHandler(pg *store.PostgresStore, redis *store.RedisStore, fastapiURL string, logger zerolog.Logger) *TaskHandler {
	return &TaskHandler{
		pg:         pg,
		redis:      redis,
		fastapiURL: fastapiURL,
		logger:     logger,
		httpClient: &http.Client{
			Transport: otelhttp.NewTransport(http.DefaultTransport),
			Timeout:   10 * time.Second,
		},
	}
}

// ListTasks handles GET /api/tasks - returns all tasks with redis caching.
func (h *TaskHandler) ListTasks(c *fiber.Ctx) error {
	ctx := c.UserContext()
	cacheKey := "tasks:list"

	// Try cache first
	cached, err := h.redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		h.logger.Debug().Msg("cache hit for tasks list")
		c.Set("Content-Type", "application/json")
		return c.SendString(cached)
	}

	tasks, err := h.pg.ListTasks(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to list tasks")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list tasks",
		})
	}

	// Ensure empty slice returns [] not null
	if tasks == nil {
		tasks = []models.Task{}
	}

	data, err := json.Marshal(tasks)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to marshal tasks")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to marshal tasks",
		})
	}

	// Cache for 30 seconds
	if setErr := h.redis.Set(ctx, cacheKey, string(data), 30*time.Second); setErr != nil {
		h.logger.Warn().Err(setErr).Msg("failed to cache tasks list")
	}

	c.Set("Content-Type", "application/json")
	return c.Send(data)
}

// GetTask handles GET /api/tasks/:id - returns a single task with redis caching.
func (h *TaskHandler) GetTask(c *fiber.Ctx) error {
	ctx := c.UserContext()

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	cacheKey := fmt.Sprintf("tasks:%d", id)

	// Try cache first
	cached, err := h.redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		h.logger.Debug().Int("id", id).Msg("cache hit for task")
		c.Set("Content-Type", "application/json")
		return c.SendString(cached)
	}

	task, err := h.pg.GetTask(ctx, id)
	if err != nil {
		h.logger.Error().Err(err).Int("id", id).Msg("failed to get task")
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": fmt.Sprintf("task %d not found", id),
		})
	}

	data, err := json.Marshal(task)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to marshal task")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to marshal task",
		})
	}

	// Cache for 60 seconds
	if setErr := h.redis.Set(ctx, cacheKey, string(data), 60*time.Second); setErr != nil {
		h.logger.Warn().Err(setErr).Msg("failed to cache task")
	}

	c.Set("Content-Type", "application/json")
	return c.Send(data)
}

// CompleteTask handles POST /api/tasks/:id/complete - calls FastAPI to mark task as completed.
func (h *TaskHandler) CompleteTask(c *fiber.Ctx) error {
	ctx := c.UserContext()

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	// Build cross-service request to FastAPI
	url := fmt.Sprintf("%s/api/tasks/%d", h.fastapiURL, id)
	body, err := json.Marshal(map[string]bool{"completed": true})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to marshal request body",
		})
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to create request to FastAPI")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create cross-service request",
		})
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.logger.Error().Err(err).Str("url", url).Msg("cross-service call to FastAPI failed")
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": "failed to call FastAPI service",
		})
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		h.logger.Error().Int("status", resp.StatusCode).Str("url", url).Msg("FastAPI returned error")
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": fmt.Sprintf("FastAPI returned status %d", resp.StatusCode),
		})
	}

	// Invalidate cache
	listKey := "tasks:list"
	taskKey := fmt.Sprintf("tasks:%d", id)
	if delErr := h.redis.Delete(ctx, listKey, taskKey); delErr != nil {
		h.logger.Warn().Err(delErr).Msg("failed to invalidate cache")
	}

	h.logger.Info().Int("id", id).Msg("task completed via FastAPI")

	return c.JSON(fiber.Map{
		"message": fmt.Sprintf("task %d marked as completed", id),
	})
}

// GetStats handles GET /api/stats - returns aggregate task statistics.
func (h *TaskHandler) GetStats(c *fiber.Ctx) error {
	ctx := c.UserContext()

	stats, err := h.pg.GetStats(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to get stats")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get stats",
		})
	}

	return c.JSON(stats)
}
