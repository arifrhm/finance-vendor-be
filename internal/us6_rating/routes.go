package us6_rating

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	ratingGroup := app.Group("/api/vendors/:id/ratings")
	ratingGroup.Post("/", handler.AddRating)
	ratingGroup.Get("/", handler.GetRatings)
}
