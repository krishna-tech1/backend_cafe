package api

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"

	db "github.com/Maestrominds/lcdp-restaurant/internal/sqlc"
)

type inventoryItemRequest struct {
	Name     string   `json:"name"`
	Quantity float64  `json:"quantity"`
	Unit     string   `json:"unit"`
	VendorID int64    `json:"vendor_id"`
	Category *string  `json:"category"`
	MinStock *float64 `json:"min_stock"`
}

type inventoryItemView struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	Unit      string  `json:"unit"`
	Category  string  `json:"category"`
	MinStock  float64 `json:"min_stock"`
	Vendor    string  `json:"vendor"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

const defaultInventoryCategory = "Pantry"
const defaultInventoryMinStock = 10.0

func (h *Handler) CreateInventoryItem(c *fiber.Ctx) error {
	var req inventoryItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_body", "invalid json body")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Unit = strings.TrimSpace(req.Unit)
	if req.Name == "" || req.Unit == "" || req.Quantity <= 0 || req.VendorID <= 0 {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "name, quantity, unit, and vendor_id are required")
	}

	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	if category == "" {
		category = defaultInventoryCategory
	}

	minStock := defaultInventoryMinStock
	if req.MinStock != nil {
		minStock = *req.MinStock
	}
	if minStock < 0 {
		return writeError(c, fiber.StatusBadRequest, "invalid_min_stock", "min_stock must be 0 or greater")
	}

	item, err := h.DB.CreateInventoryItem(context.Background(), db.CreateInventoryItemParams{
		Name:     req.Name,
		Quantity: req.Quantity,
		Unit:     req.Unit,
		Category: category,
		MinStock: minStock,
		VendorID: req.VendorID,
	})
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) ListInventoryItems(c *fiber.Ctx) error {
	ctx := context.Background()
	items, err := h.DB.ListInventoryItems(ctx)
	if err != nil {
		return handleDBError(c, err)
	}

	vendors, err := h.DB.ListVendors(ctx)
	if err != nil {
		return handleDBError(c, err)
	}

	vendorNames := make(map[int64]string, len(vendors))
	for _, vendor := range vendors {
		vendorNames[vendor.ID] = vendor.Name
	}

	views := make([]inventoryItemView, 0, len(items))
	for _, item := range items {
		views = append(views, inventoryItemView{
			ID:        item.ID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			Unit:      item.Unit,
			Category:  item.Category,
			MinStock:  item.MinStock,
			Vendor:    vendorNames[item.VendorID],
			CreatedAt: formatTime(item.CreatedAt),
			UpdatedAt: formatTime(item.UpdatedAt),
		})
	}

	return c.Status(fiber.StatusOK).JSON(views)
}

func (h *Handler) GetInventoryItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	ctx := context.Background()
	item, err := h.DB.GetInventoryItem(ctx, id)
	if err != nil {
		return handleDBError(c, err)
	}

	vendor, err := h.DB.GetVendor(ctx, item.VendorID)
	if err != nil {
		return handleDBError(c, err)
	}

	view := inventoryItemView{
		ID:        item.ID,
		Name:      item.Name,
		Quantity:  item.Quantity,
		Unit:      item.Unit,
		Category:  item.Category,
		MinStock:  item.MinStock,
		Vendor:    vendor.Name,
		CreatedAt: formatTime(item.CreatedAt),
		UpdatedAt: formatTime(item.UpdatedAt),
	}

	return c.Status(fiber.StatusOK).JSON(view)
}

func (h *Handler) UpdateInventoryItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	var req inventoryItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_body", "invalid json body")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Unit = strings.TrimSpace(req.Unit)
	if req.Name == "" || req.Unit == "" || req.Quantity <= 0 || req.VendorID <= 0 {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "name, quantity, unit, and vendor_id are required")
	}

	ctx := context.Background()
	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	minStock := defaultInventoryMinStock
	if req.MinStock != nil {
		minStock = *req.MinStock
	}
	if minStock < 0 {
		return writeError(c, fiber.StatusBadRequest, "invalid_min_stock", "min_stock must be 0 or greater")
	}

	if category == "" || req.MinStock == nil {
		existing, err := h.DB.GetInventoryItem(ctx, id)
		if err != nil {
			return handleDBError(c, err)
		}
		if category == "" {
			category = existing.Category
		}
		if category == "" {
			category = defaultInventoryCategory
		}
		if req.MinStock == nil {
			minStock = existing.MinStock
		}
	}

	item, err := h.DB.UpdateInventoryItem(ctx, db.UpdateInventoryItemParams{
		ID:       id,
		Name:     req.Name,
		Quantity: req.Quantity,
		Unit:     req.Unit,
		Category: category,
		MinStock: minStock,
		VendorID: req.VendorID,
	})
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(item)
}

func (h *Handler) DeleteInventoryItem(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	if err := h.DB.DeleteInventoryItem(context.Background(), id); err != nil {
		return handleDBError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
