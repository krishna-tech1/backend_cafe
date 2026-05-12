package api

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/Maestrominds/lcdp-restaurant/internal/sqlc"
)

type orderRequest struct {
	MenuItemID int64  `json:"menu_item_id"`
	Quantity   int32  `json:"quantity"`
	TableID    int64  `json:"table_id"`
	OrderedAt  string `json:"ordered_at"`
}

type orderView struct {
	ID          int64  `json:"id"`
	MenuItemID  int64  `json:"menu_item_id"` // Added this
	MenuItem    string `json:"menu_item"`
	Quantity    int32  `json:"quantity"`
	TableNumber int32  `json:"table_number"`
	OrderedAt   string `json:"ordered_at"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (h *Handler) CreateOrder(c *fiber.Ctx) error {
	var req orderRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_body", "invalid json body")
	}

	if req.MenuItemID <= 0 || req.TableID <= 0 || req.Quantity <= 0 {
		return writeError(c, fiber.StatusBadRequest, "missing_fields", "menu_item_id, table_id, and quantity are required")
	}

	orderedAt := time.Now()
	if strings.TrimSpace(req.OrderedAt) != "" {
		parsed, err := parseTimestamp(req.OrderedAt)
		if err != nil {
			return writeError(c, fiber.StatusBadRequest, "invalid_timestamp", "ordered_at must be RFC3339")
		}
		orderedAt = parsed
	}

	order, err := h.DB.CreateOrder(context.Background(), db.CreateOrderParams{
		MenuItemID: req.MenuItemID,
		Quantity:   req.Quantity,
		TableID:    req.TableID,
		OrderedAt:  pgtype.Timestamptz{Time: orderedAt, Valid: true},
	})
	if err != nil {
		return handleDBError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(order)
}

func (h *Handler) ListOrders(c *fiber.Ctx) error {
	ctx := context.Background()
	orders, err := h.DB.ListOrders(ctx)
	if err != nil {
		return handleDBError(c, err)
	}

	menuItems, err := h.DB.ListMenuItems(ctx)
	if err != nil {
		return handleDBError(c, err)
	}
	menuNames := make(map[int64]string, len(menuItems))
	for _, item := range menuItems {
		menuNames[item.ID] = item.Name
	}

	tables, err := h.DB.ListDiningTables(ctx)
	if err != nil {
		return handleDBError(c, err)
	}
	tableNumbers := make(map[int64]int32, len(tables))
	for _, table := range tables {
		tableNumbers[table.ID] = table.Number
	}

	views := make([]orderView, 0, len(orders))
	for _, order := range orders {
		views = append(views, orderView{
			ID:          order.ID,
			MenuItemID:  order.MenuItemID, // Map this
			MenuItem:    menuNames[order.MenuItemID],
			Quantity:    order.Quantity,
			TableNumber: tableNumbers[order.TableID],
			OrderedAt:   formatTime(order.OrderedAt),
			CreatedAt:   formatTime(order.CreatedAt),
			UpdatedAt:   formatTime(order.UpdatedAt),
		})
	}

	return c.Status(fiber.StatusOK).JSON(views)
}


func (h *Handler) GetOrder(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	ctx := context.Background()
	order, err := h.DB.GetOrder(ctx, id)
	if err != nil {
		return handleDBError(c, err)
	}

	menuItem, err := h.DB.GetMenuItem(ctx, order.MenuItemID)
	if err != nil {
		return handleDBError(c, err)
	}

	table, err := h.DB.GetDiningTable(ctx, order.TableID)
	if err != nil {
		return handleDBError(c, err)
	}

	view := orderView{
		ID:          order.ID,
		MenuItem:    menuItem.Name,
		Quantity:    order.Quantity,
		TableNumber: table.Number,
		OrderedAt:   formatTime(order.OrderedAt),
		CreatedAt:   formatTime(order.CreatedAt),
		UpdatedAt:   formatTime(order.UpdatedAt),
	}

	return c.Status(fiber.StatusOK).JSON(view)
}

func (h *Handler) DeleteOrder(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error())
	}

	if err := h.DB.DeleteOrder(context.Background(), id); err != nil {
		return handleDBError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
