package api

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListAlerts(c *fiber.Ctx) error {
	ctx := context.Background()
	alerts := make([]fiber.Map, 0)

	// Low Stock Alerts
	items, err := h.DB.GetLowStockItems(ctx)
	if err == nil {
		for _, item := range items {
			alerts = append(alerts, fiber.Map{
				"id":          fmt.Sprintf("stock-%s", item.Name),
				"type":        "low_stock",
				"title":       "Low Stock: " + item.Name,
				"description": fmt.Sprintf("%s is running low (%.2f %s left, min %.2f)", item.Name, item.Current, item.Unit, item.Threshold),
				"severity":    item.Severity,
				"read":        false,
				"timestamp":   time.Now(),
			})
		}
	}

	// Overdue Bill Alerts
	bills, err := h.DB.GetOverdueBills(ctx)
	if err == nil {
		for _, bill := range bills {
			dueDate := formatDate(bill.DueDate)
			alerts = append(alerts, fiber.Map{
				"id":          fmt.Sprintf("bill-%d", bill.ID),
				"type":        "overdue",
				"title":       "Payment Overdue",
				"description": fmt.Sprintf("Invoice from %s (₹%.2f) was due on %s", bill.Name, bill.Amount, dueDate),
				"severity":    "warning",
				"read":        false,
				"timestamp":   time.Now(),
			})
		}
	}

	return c.JSON(alerts)
}
