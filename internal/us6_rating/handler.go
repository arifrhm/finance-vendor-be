package us6_rating

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// AddRating godoc
//
//	@Summary		Add rating to vendor
//	@Description	Add a rating and review to a vendor
//	@Tags			ratings
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string	true	"Vendor ID"
//	@Param			request	body	object	true	"Rating request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/{id}/ratings [post]
func (h *Handler) AddRating(c *fiber.Ctx) error {
	vendorID := c.Params("id")
	var req struct {
		UserID string `json:"user_id"`
		Score  int    `json:"score"`
		Review string `json:"review"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	if err := h.service.AddRating(vendorID, req.UserID, req.Score, req.Review); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Rating added successfully"})
}

// GetRatings godoc
//
//	@Summary		Get ratings for vendor
//	@Description	Get all ratings for a specific vendor
//	@Tags			ratings
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Vendor ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/api/vendors/{id}/ratings [get]
func (h *Handler) GetRatings(c *fiber.Ctx) error {
	vendorID := c.Params("id")
	ratings, err := h.service.GetRatings(vendorID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Ratings retrieved successfully", "data": ratings})
}
