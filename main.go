package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Maestrominds/lcdp-restaurant/internal/api"
	"github.com/Maestrominds/lcdp-restaurant/internal/config"
	db "github.com/Maestrominds/lcdp-restaurant/internal/sqlc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	app := fiber.New()
	app.Use(logger.New())

	handler := api.NewHandler(cfg, db.New(pool))
	handler.Register(app)

	log.Fatal(app.Listen(cfg.Addr))
}
