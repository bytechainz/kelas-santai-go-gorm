package main

import (
	"kelas-santai-go-gorm/controller"
	"kelas-santai-go-gorm/database"
	"kelas-santai-go-gorm/middleware"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// call database conn
	database.ConnectDB()

	user := app.Group("/user")

	user.Post("/createUsers", controller.CreateUser)	
	user.Get("/getUsers", controller.GetUsers)
	user.Put("/updateUsers", controller.UpdateUser)
	user.Delete("/deleteUsers", controller.DeleteUser)
	user.Post("/login", controller.LoginUsers)

	user.Get("/profile", middleware.JwtProtect() ,controller.GetProfileFromToken)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("backend is running")
	})

	log.Fatal(app.Listen(":3000"))
}