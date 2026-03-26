package api

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App, h *Handler) {
	v1 := app.Group("api/v1")
	v1.Post("/jobs", h.EnqueueJob)
	v1.Get("/jobs/:id", h.GetJob)
}
