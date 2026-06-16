package routes

import (
	"github.com/example/go-users-api/internal/handler"
	"github.com/gofiber/fiber/v2"
)

// Register wires all application routes onto the given Fiber app.
func Register(app *fiber.App, h *handler.UserHandler) {
	api := app.Group("/api/v1")

	users := api.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUserByID)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)

	// Health-check endpoint (useful for Docker / k8s probes)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
}
