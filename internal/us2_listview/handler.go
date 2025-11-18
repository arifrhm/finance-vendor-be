package us2_listview

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetVendorsList godoc
//
//	@Summary		Get vendors list with pagination and filters
//	@Description	Get a paginated list of vendors with optional sorting and filtering
//	@Tags			vendors
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ListViewRequest	true	"List view request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/list [post]
func (h *Handler) GetVendorsList(c *fiber.Ctx) error {
	var req ListViewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	response, err := h.service.GetVendorsList(req)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Vendors list retrieved successfully", "data": response})
}
