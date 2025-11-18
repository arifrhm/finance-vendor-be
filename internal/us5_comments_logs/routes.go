package us5_comments_logs

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	commentsGroup := app.Group("/api/vendors/:id/comments")
	commentsGroup.Post("/", handler.AddComment)
	commentsGroup.Get("/", handler.GetComments)
}
