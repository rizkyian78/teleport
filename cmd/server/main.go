package main

import (
	"log"
	"smartload/internal/api"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		BodyLimit: 2 * 1024 * 1024, // 2MB → auto 413
	})

	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/api/v1/load-optimizer/optimize", api.OptimizeHandler)

	log.Println("SmartLoad API running on :8080")
	log.Fatal(app.Listen(":8080"))
}
