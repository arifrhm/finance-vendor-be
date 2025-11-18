package us4_status

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	statusGroup := app.Group("/api/vendors/:id/status")
	statusGroup.Put("/", handler.UpdateStatus)
}
