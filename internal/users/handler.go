package users

import (
	"github.com/axolotl-go/FORT/pkg/crypto"
	"github.com/gofiber/fiber/v3"
)

func Create(c fiber.Ctx) error {
	var user User

	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Bad Body",
		})
	}

	hash, _ := crypto.HashPassword(user.Password)
	user.Password = hash

	return c.JSON("")
}
