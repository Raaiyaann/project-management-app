package controllers

import (
	"github.com/Raaiyaann/project-management-app/models"
	"github.com/Raaiyaann/project-management-app/services"
	"github.com/Raaiyaann/project-management-app/utils"
	"github.com/gofiber/fiber/v3"
)

type UserController struct {
	service services.UserService
}

func NewUserController(s services.UserService) *UserController { // constructor untuk buat instance dari userController
	return &UserController{service: s}
}

func (c *UserController) Register(ctx fiber.Ctx) error {
	user := new(models.User)
	if err := ctx.Bind().Body(user); err != nil { // Bind.Body(user) ini metode untuk parsing body request jadi struct
		return utils.Failure(ctx, fiber.StatusBadRequest, "Invalid request body", err.Error()) // err itu tidak bisa langsung ditaruh jadi argumen, karena parameter error di utils failure harus bertipe string, makanya di hubungkan fungsi Error()
	}
	if err := c.service.Register(user); err != nil {
		return utils.Failure(ctx, fiber.StatusBadRequest, "Failed to register user", err.Error())
	}
	return utils.Success(ctx, "Register success!", user)
}
