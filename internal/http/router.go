package http

import (
	"github.com/axolotl-go/FORT/internal/users"
	"github.com/gofiber/fiber/v3"
)

func SetupRouter(App *fiber.App) {

	api := App.Group("/api")

	api.Get("/user", users.Create)

}
