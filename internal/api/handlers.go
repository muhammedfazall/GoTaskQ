package api

import (
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/muhammedfazall/GoTaskQ/internal/broker"
	"github.com/muhammedfazall/GoTaskQ/internal/job"
)

type Handler struct {
	repo *job.Repository
	broker *broker.Broker
}

func NewHandler(repo *job.Repository, b *broker.Broker) *Handler {
	return &Handler{repo: repo, broker: b}
}

type EnqueueRequest struct {
	Type       string         `json:"type"`
	Payload    map[string]any `json:"payload"`
	Priority   int            `json:"priority"`
	MaxRetries int            `json:"max_retries"`
}

func (h *Handler) EnqueueJob(c *fiber.Ctx) error {
	var req EnqueueRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":"invalid request body",
		})
	}

	if req.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":"job type is required",
		})
	}

	payloadBytes , err := json.Marshal(req.Payload)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to encode payload",
		})
	}

	j := &job.Job{
		Type: req.Type,
		Payload: json.RawMessage(payloadBytes),
		Priority: req.Priority,
		MaxRetries: req.MaxRetries,
		RunAt: time.Now(),
	}

	if j.MaxRetries == 0 {
		j.MaxRetries = 3
	}

	if err := h.repo.Create(c.Context(), j); err != nil{
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to enqueue job",
		})
	}

	// Push to Redis queue
	if err := h.broker.Push(c.Context(), broker.JobMessage{
		ID:       j.ID,
		Type:     j.Type,
		Priority: j.Priority,
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to push job to queue",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(j)
}

func (h *Handler) GetJob(c *fiber.Ctx) error {
	id := c.Params("id")

	j,err := h.repo.GetByID(c.Context(),id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":"job npot found",
		})
	}

	return c.JSON(j)
}