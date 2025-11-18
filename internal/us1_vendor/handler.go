package us1_vendor

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateVendor godoc
//
//	@Summary		Create a new vendor
//	@Description	Create a new vendor with all details
//	@Tags			vendors
//	@Accept			json
//	@Produce		json
//	@Param			vendor	body		Vendor	true	"Vendor data"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors [post]
func (h *Handler) CreateVendor(c *fiber.Ctx) error {
	var vendor Vendor
	if err := c.BodyParser(&vendor); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	if err := h.service.CreateVendor(&vendor); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Vendor created successfully", "data": vendor})
}

// GetVendor godoc
//
//	@Summary		Get vendor by ID
//	@Description	Get a vendor by its ID
//	@Tags			vendors
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"Vendor ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/api/vendors/{id} [get]
func (h *Handler) GetVendor(c *fiber.Ctx) error {
	id := c.Params("id")
	vendor, err := h.service.GetVendorByID(id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Vendor retrieved successfully", "data": vendor})
}

// UpdateVendor godoc
//
//	@Summary		Update vendor
//	@Description	Update an existing vendor
//	@Tags			vendors
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string	true	"Vendor ID"
//	@Param			vendor	body	Vendor	true	"Updated vendor data"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/api/vendors/{id} [put]
func (h *Handler) UpdateVendor(c *fiber.Ctx) error {
	id := c.Params("id")
	var vendor Vendor
	if err := c.BodyParser(&vendor); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": "Invalid input"})
	}

	if err := h.service.UpdateVendor(id, &vendor); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Vendor updated successfully"})
}

// DeleteVendor godoc
//
//	@Summary		Delete vendor
//	@Description	Delete a vendor by ID
//	@Tags			vendors
//	@Accept			json
//	@Produce		json
//	@Param			id	path	string	true	"Vendor ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/api/vendors/{id} [delete]
func (h *Handler) DeleteVendor(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.DeleteVendor(id); err != nil {
		return c.JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Vendor deleted successfully"})
}
