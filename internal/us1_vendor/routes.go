package us1_vendor

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	vendorGroup := app.Group("/api/vendors")
	vendorGroup.Post("/", handler.CreateVendor)
	vendorGroup.Get("/:id", handler.GetVendor)
	vendorGroup.Put("/:id", handler.UpdateVendor)
	vendorGroup.Delete("/:id", handler.DeleteVendor)
}
