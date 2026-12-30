package main

import (
	"log"

	"github.com/Raaiyaann/project-management-app/config"
	"github.com/Raaiyaann/project-management-app/controllers"
	"github.com/Raaiyaann/project-management-app/database/seed"
	"github.com/Raaiyaann/project-management-app/repositories"
	"github.com/Raaiyaann/project-management-app/routes"
	"github.com/Raaiyaann/project-management-app/services"
	"github.com/gofiber/fiber/v3"
)

func main() {
	config.LoadEnv()
	config.ConnectDB()
	seed.SeedAdmin()

	app := fiber.New()

	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	routes.Setup(app, userController)
	port := config.AppConfig.AppPort
	log.Println("server is running on Port:", port)
	log.Fatal(app.Listen(":" + port)) // kalau ada error nanti sudah di tangani sekalian log.Fatal()
}
