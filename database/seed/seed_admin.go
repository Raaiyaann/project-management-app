package seed

import (
	"log"

	"github.com/google/uuid"

	"github.com/Raaiyaann/project-management-app/config"
	"github.com/Raaiyaann/project-management-app/models"
	"github.com/Raaiyaann/project-management-app/utils"
)

func SeedAdmin() {
	password, _ := utils.HashPassword("admin123")

	admin := models.User{
		Name:     "Super admin",
		Email:    "admin@example.com",
		Password: password,
		Role:     "admin",
		PublicID: uuid.New(),
	}
	if err := config.DB.FirstOrCreate(&admin, models.User{Email: admin.Email}).Error; err != nil {
		log.Println("Failed to Seed admin", err)
	} else {
		log.Println("Admin user seeded!")
	}

}
