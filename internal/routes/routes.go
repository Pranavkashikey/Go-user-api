package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/user/go-user-api/internal/handler"
	"github.com/user/go-user-api/internal/middleware"
)

// Register wires all routes onto the given Fiber app.
func Register(app *fiber.App, userHandler *handler.UserHandler) {
	// Global middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// User resource
	users := app.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
