package us5_comments_logs

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// AddComment godoc
//
//	@Summary		Add comment to vendor
//	@Description	Add a comment to a vendor with optional mentions
//	@Tags			comments
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string	true	"Vendor ID"
//	@Param			request	body	object	true	"Comment request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/{id}/comments [post]
func (h *Handler) AddComment(c *fiber.Ctx) error {
	vendorID := c.Params("id")
	var req struct {
		UserID   string   `json:"user_id"`
		Message  string   `json:"message"`
		Mentions []string `json:"mentions"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	if err := h.service.CreateComment(vendorID, req.UserID, req.Message, req.Mentions); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Comment added successfully"})
}

// GetComments godoc
//
//	@Summary		Get comments for vendor
//	@Description	Get all comments for a specific vendor
//	@Tags			comments
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Vendor ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/api/vendors/{id}/comments [get]
func (h *Handler) GetComments(c *fiber.Ctx) error {
	vendorID := c.Params("id")
	comments, err := h.service.GetComments(vendorID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Comments retrieved successfully", "data": comments})
}
