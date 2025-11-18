package us3_import_export

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Import godoc
//
//	@Summary		Import vendors from CSV or XLSX
//	@Description	Import vendor data from CSV or XLSX file
//	@Tags			import-export
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ImportRequest	true	"Import request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/import-export/import [post]
func (h *Handler) Import(c *fiber.Ctx) error {
	var req ImportRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	var err error
	if req.FileType == "csv" {
		err = h.service.ImportCSV(req.Data)
	} else if req.FileType == "xlsx" {
		err = h.service.ImportXLS(req.Data)
	} else {
		return c.JSON(fiber.Map{"success": false, "message": "Unsupported file type"})
	}

	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Import successful"})
}

// Export godoc
//
//	@Summary		Export vendors to CSV or XLSX
//	@Description	Export vendor data to CSV or XLSX file
//	@Tags			import-export
//	@Accept			json
//	@Produce		octet-stream
//	@Param			type	query		string	true	"File type (csv or xlsx)"
//	@Success		200		{string}	string	"File data"
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/import-export/export [get]
func (h *Handler) Export(c *fiber.Ctx) error {
	fileType := c.Query("type")
	var data []byte
	var err error
	if fileType == "csv" {
		data, err = h.service.ExportCSV()
	} else if fileType == "xlsx" {
		data, err = h.service.ExportXLS()
	} else {
		return c.JSON(fiber.Map{"success": false, "message": "Unsupported file type"})
	}

	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.Send(data)
}
