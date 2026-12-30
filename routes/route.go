package routes

import (
	"github.com/Raaiyaann/project-management-app/controllers"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/joho/godotenv"
)

func Setup(app *fiber.App, uc *controllers.UserController) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	app.Post("/v1/auth/register", uc.Register)
	app.Post("/v1/auth/login", uc.Login)
}

// Saat ada user/Postman mengirim POST /v1/auth/register beserta JSON (misal name, email,
//   password), ini urutan prosesnya dari awal sampai selesai:

//   1. Fiber menerima request (routes/route.go)
//   Fiber mencocokkan method POST dan path /v1/auth/register, membuat objek ctx (berisi data
//   request & cara kirim response), lalu memanggil uc.Register(ctx).
//   2. Controller membaca data (controllers/user_controller.go)
//       • user := new(models.User) → menyiapkan struct kosong.
//       • ctx.Bind().Body(user) → mengubah JSON dari request menjadi isi struct user.
//           • Jika format JSON rusak/gagal → langsung return utils.Failure(..., 400, ...) dan
//           proses berhenti di sini.
//       • Jika aman → memanggil c.service.Register(user).
//   3. Service menjalankan logika bisnis (services/user_service.go)
//       • Memanggil s.repo.FindByEmail(user.Email) untuk cek apakah email sudah terdaftar.
//           • Jika existingUser.InternalID != 0 → mengembalikan error "email already
//           registered".
//       • Memanggil utils.HashPassword(user.Password) untuk meng-hash password.
//       • Mengisi user.PublicID = uuid.New() dan user.Role = "user".
//       • Memanggil s.repo.Create(user) untuk menyimpan user baru.
//   4. Repository berbicara ke database (repositories/user_repository.go)
//       • FindByEmail menjalankan query SELECT lewat config.DB.Where("email= ?", email).
//       First(&user).
//       • Create menjalankan query INSERT lewat config.DB.Create(user).
//       • Hasil/error dari database dikembalikan naik ke Service, lalu ke Controller.
//   5. Controller mengirim response balik ke client
//       • Jika c.service.Register(user) mengembalikan err != nil → kirim JSON error lewat
//       utils.Failure(...).
//       • Jika berhasil (err == nil) → kirim JSON sukses lewat utils.Success(ctx, "Register
//       success!", user).
