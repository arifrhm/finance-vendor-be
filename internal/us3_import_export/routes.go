package us3_import_export

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *Handler) {
	importExportGroup := app.Group("/api/vendors/import-export")
	importExportGroup.Post("/import", handler.Import)
	importExportGroup.Get("/export", handler.Export)
}
