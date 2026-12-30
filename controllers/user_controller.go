package controllers

import (
	"github.com/Raaiyaann/project-management-app/models"
	"github.com/Raaiyaann/project-management-app/services"
	"github.com/Raaiyaann/project-management-app/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/jinzhu/copier"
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
	var userResponse models.UserResponse
	_ = copier.Copy(&userResponse, user) // nanti akan copy dari user ke userResponse. user itu tdk perlu lagi &user, karena sudah bertipe data *models.User
	return utils.Success(ctx, "Register success!", userResponse)
}

func (c *UserController) Login(ctx fiber.Ctx) error {
	// membuat struct untuk menerima input dari client (email dan password sj)
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := ctx.Bind().Body(&body); err != nil {
		return utils.Failure(ctx, fiber.StatusBadRequest, "Invalid request", err.Error())
	}
	user, err := c.service.Login(body.Email, body.Password)
	if err != nil {
		return utils.Failure(ctx, fiber.StatusUnauthorized, "Login failed", err.Error())
	}
	token, _ := utils.GenerateToken(user.InternalID, user.Role, user.Email, user.PublicID)
	refreshToken, _ := utils.GenerateRefreshToken(user.InternalID)

	var userResponse models.UserResponse
	_ = copier.Copy(&userResponse, user) // user itu tdk perlu lagi &user, karena sudah bertipe data *models.User
	return utils.Success(ctx, "Login Successfull!", fiber.Map{
		"access_token":  token,
		"refresh_token": refreshToken,
		"user":          userResponse,
	})
}
