package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Maestrominds/lcdp-restaurant/internal/config"
	db "github.com/Maestrominds/lcdp-restaurant/internal/sqlc"
)

type Handler struct {
	DB     *db.Queries
	Config config.Config
}

func NewHandler(cfg config.Config, queries *db.Queries) *Handler {
	return &Handler{DB: queries, Config: cfg}
}

func (h *Handler) Register(app *fiber.App) {
	app.Get("/login", h.GetLogin)
	app.Post("/login/verify", h.VerifyLogin)

	protected := app.Group("", h.AuthMiddleware())

	protected.Get("/users", h.ListUsers)
	protected.Post("/users", h.CreateUser)
	protected.Get("/users/:id", h.GetUser)
	protected.Put("/users/:id", h.UpdateUser)
	protected.Delete("/users/:id", h.DeleteUser)

	protected.Get("/dining-tables", h.ListDiningTables)
	protected.Post("/dining-tables", h.CreateDiningTable)
	protected.Get("/dining-tables/:id", h.GetDiningTable)
	protected.Patch("/dining-tables/:id/status", h.PatchDiningTableStatus)
	protected.Delete("/dining-tables/:id", h.DeleteDiningTable)

	protected.Get("/menu-items", h.ListMenuItems)
	protected.Post("/menu-items", h.CreateMenuItem)
	protected.Get("/menu-items/:id", h.GetMenuItem)
	protected.Put("/menu-items/:id", h.UpdateMenuItem)
	protected.Delete("/menu-items/:id", h.DeleteMenuItem)

	protected.Get("/vendors", h.ListVendors)
	protected.Post("/vendors", h.CreateVendor)
	protected.Get("/vendors/:id", h.GetVendor)
	protected.Put("/vendors/:id", h.UpdateVendor)
	protected.Delete("/vendors/:id", h.DeleteVendor)

	protected.Get("/inventory-items", h.ListInventoryItems)
	protected.Post("/inventory-items", h.CreateInventoryItem)
	protected.Get("/inventory-items/:id", h.GetInventoryItem)
	protected.Put("/inventory-items/:id", h.UpdateInventoryItem)
	protected.Delete("/inventory-items/:id", h.DeleteInventoryItem)

	protected.Get("/bills", h.ListBills)
	protected.Post("/bills", h.CreateBill)
	protected.Get("/bills/:id", h.GetBill)
	protected.Put("/bills/:id", h.UpdateBill)
	protected.Delete("/bills/:id", h.DeleteBill)

	protected.Get("/orders", h.ListOrders)
	protected.Post("/orders", h.CreateOrder)
	protected.Get("/orders/:id", h.GetOrder)
	protected.Delete("/orders/:id", h.DeleteOrder)

	protected.Get("/ingredients", h.ListIngredients)
	protected.Post("/ingredients", h.CreateIngredient)
	protected.Get("/ingredients/:id", h.GetIngredient)
	protected.Put("/ingredients/:id", h.UpdateIngredient)
	protected.Delete("/ingredients/:id", h.DeleteIngredient)

	protected.Get("/alerts", h.ListAlerts)

	protected.Get("/analytics/overview", h.GetAnalyticsOverview)
	protected.Get("/analytics/revenue", h.GetAnalyticsRevenue)
	protected.Get("/analytics/sales", h.GetAnalyticsSales)
	protected.Get("/analytics/inventory", h.GetAnalyticsInventory)
}
