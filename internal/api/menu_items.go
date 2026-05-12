package api

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"

	db "github.com/Maestrominds/lcdp-restaurant/internal/sqlc"
)

type menuItemRequest struct {
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	IsAvailable *bool   `json:"is_available"`
	Category    *string `json:"category"`
}

const defaultMenuCategory = "mains"

func (h *Handler) CreateMenuItem(c *fiber.Ctx) error {
	var req menuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_body", "invalid json body")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || req.Price <= 0 {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "name and price are required")
	}

	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	if category == "" {
		category = defaultMenuCategory
	}

	isAvailable := true
	if req.IsAvailable != nil {
		isAvailable = *req.IsAvailable
	}

	item, err := h.DB.CreateMenuItem(context.Background(), db.CreateMenuItemParams{
		Name:        req.Name,
		Price:       req.Price,
		IsAvailable: isAvailable,
		Category:    category,
	})
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) ListMenuItems(c *fiber.Ctx) error {
	items, err := h.DB.ListMenuItems(context.Background())
	if err != nil {
		return handleDBError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(items)
}

func (h *Handler) GetMenuItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	item, err := h.DB.GetMenuItem(context.Background(), id)
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(item)
}

func (h *Handler) UpdateMenuItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	var req menuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_body", "invalid json body")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || req.Price <= 0 {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "name and price are required")
	}

	if req.IsAvailable == nil {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "is_available is required")
	}

	ctx := context.Background()
	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	if category == "" {
		existing, err := h.DB.GetMenuItem(ctx, id)
		if err != nil {
			return handleDBError(c, err)
		}
		category = existing.Category
	}
	if category == "" {
		category = defaultMenuCategory
	}

	item, err := h.DB.UpdateMenuItem(ctx, db.UpdateMenuItemParams{
		ID:          id,
		Name:        req.Name,
		Price:       req.Price,
		IsAvailable: *req.IsAvailable,
		Category:    category,
	})
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(item)
}

func (h *Handler) DeleteMenuItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	if err := h.DB.DeleteMenuItem(context.Background(), id); err != nil {
		return handleDBError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
