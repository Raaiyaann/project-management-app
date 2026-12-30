package repositories

import (
	"github.com/Raaiyaann/project-management-app/config"
	"github.com/Raaiyaann/project-management-app/models"
)

type UserRepository interface {
	Create(user *models.User) error
	FindByEmail(email string) (*models.User, error)
}
type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}
func (r *userRepository) Create(user *models.User) error { // ingat ini method dari struct userRepository{}, karena ada reciver yang merujuk ke situ
	return config.DB.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*models.User,error){
	var user models.User
	err := config.DB.Where("email= ?", email).First(&user).Error
	return &user, err
}

//  1. userRepository = dianggap seperti class-nya (di Go disebut struct).
//   2. Create()  = method yang menempel ke userRepository.
//   3. NewUserRepository()  = fungsi untuk membuat objek dari (mirip constructor kalau di bahasa oop)
//   userRepository{} tadi agar bisa dipakai dari luar package.
//   4. UserRepository (interface) = label/daftar tombol yang bilang: "objek yang dikembalikan
//   NewUserRepository() ini pasti punya method Create()."

// intinya ini menyembunyikan proses/logika kode method Create().
