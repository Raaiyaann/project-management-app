package services

import (
	"errors"

	"github.com/Raaiyaann/project-management-app/models"
	"github.com/Raaiyaann/project-management-app/repositories"
	"github.com/Raaiyaann/project-management-app/utils"
	"github.com/google/uuid"
)

type UserService interface {
	Register(user *models.User) error
	Login(email, password string) (*models.User, error)
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) Register(user *models.User) error {
	// cek email yang terdaftar, apakah sudah dipakai atau belum
	existingUser, _ := s.repo.FindByEmail(user.Email)
	if existingUser.InternalID != 0 { // disini tidak digunakan variabel error(jadi "_") karena untuk cek sudah atau belum ada nya email itu tidak menggunakan error
		return errors.New("email already registered")
	}
	// membuat hashing dari passwordnya
	hased, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hased
	// set role
	user.PublicID = uuid.New() // generate uuid
	user.Role = "user"         // membatasi orang yang registrasi hanya jadi user saja, tidak bisa role lain
	// simpan user (kita gunakan fungsi create dari repositories)
	return s.repo.Create(user)
}

func (s *userService) Login(email, password string) (*models.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("invalid credential")
	}
	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, errors.New("invalid credential")
	}
	return user, nil
}
