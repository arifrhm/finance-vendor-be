package us4_status

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// UpdateStatus godoc
//
//	@Summary		Update vendor status
//	@Description	Update the status of a vendor with reason
//	@Tags			status
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string	true	"Vendor ID"
//	@Param			request	body	object	true	"Status update request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/{id}/status [put]
func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	vendorID := c.Params("id")
	var req struct {
		NewStatus string `json:"new_status"`
		Reason    string `json:"reason"`
		UserID    string `json:"user_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	if err := h.service.UpdateStatus(vendorID, req.NewStatus, req.Reason, req.UserID); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Status updated successfully"})
}
