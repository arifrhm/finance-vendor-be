package us2_listview

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	listviewGroup := app.Group("/api/vendors/list")
	listviewGroup.Post("/", handler.GetVendorsList)
}
