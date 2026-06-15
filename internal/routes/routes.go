package routes

import (
	"github.com/gofiber/fiber/v2"
	"user-api/internal/handler"
	"user-api/internal/middleware"
	"go.uber.org/zap"
)

func RegisterRoutes(userHandler *handler.UserHandler, log *zap.Logger) *fiber.App {
	app := fiber.New()
	app.Use(middleware.RequestLogger(log))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	users := app.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.GetAllUsers)
	users.Get("/:id", userHandler.GetUserByID)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)

	return app
}
