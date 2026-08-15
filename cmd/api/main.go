package main

import (
	"fmt"
	"log"

	"github.com/axolotl-go/FORT/db"
	"github.com/axolotl-go/FORT/internal/http"
	"github.com/axolotl-go/FORT/internal/users"
	"github.com/gofiber/fiber/v3"
)

func main() {
	fmt.Println("Hello FORT")

	db.DB.AutoMigrate(users.User{})

	app := fiber.New()
	http.SetupRouter(app)

	log.Fatal(app.Listen(":8080"))
}
