package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// variabel untuk menyimpan koneksi databasenya dan konfignya
var (
	DB        *gorm.DB
	AppConfig *Config // variabel ini nanti akan menyimpan semua variabel konfigurasi yang ada di .env
)

type Config struct {
	AppPort          string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	JWTSecret        string
	JWTExpireMinutes string
	JWTRefreshToken  string
	JWTExpire        string
}

// membuat fungsi untuk membaca file .env agar bisa dimasukan ke variabel "AppConfig" dan bisa diproses
// disini gunannya dependency go yaitu "github.com/joho/godotenv"

func LoadEnv() { // fungsi untuk load data di file .env, ini nanti disimpan ke dalam environment variabel di sistem, JADI untuk ambil nilai nya menggunakan package os dari golang
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}
	AppConfig = &Config{
		AppPort:          getEnv("PORT", "3030"), // jadi kita isi nilai yang sesuai di .env nantinya, "key,  nilaiDefault (kalau misal di .env tidak ada nilainya ditaruh)"
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432 "),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "password"),
		DBName:           getEnv("DB_NAME", "project-management-app"),
		JWTSecret:        getEnv("JWT_SECRET", "rahasia"),
		JWTExpireMinutes: getEnv("JWT_EXPIRY_MINUTES ", "60"),
		JWTRefreshToken:  getEnv("REFRESH_TOKEN_EXPIRED ", "24h"),
	}
}

// key itu namaVaribel dan Value itu nilai varibel yang ada di .env
func getEnv(key string, fallback string) string {
	value, exist := os.LookupEnv(key) // fungsi LookupEnv ini mengembalikan 2 nilai, makanya ditampun 2 variabel
	if exist {
		return value
	} else {
		return fallback // fallback ini nilai default
	}
}

func ConnectDB() {
	cfg := AppConfig // mengambil konfigurasi yang sudah di load dari loadEnv()

	// data source name
	dsn := fmt.Sprintf("host=%s port=%s user=%s password= %s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

	// open connection ke database (menggunakan fungsi gorm)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{}) // fungsi ini mengembalikan 2 nilai
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	sqlDB, err := db.DB() // mengembalikan 2 nilai, pointer sqlDB dan error
	if err != nil {
		log.Fatal("Failed to get database instance", err)
	}
	// sqlDB akan memberikan akses ke pengaturan pool
	sqlDB.SetMaxIdleConns(10)           // jumlah koneksi yang ditahan untuk bisa di reuse, agar bisa mengurangi overhead buka tutup koneksi
	sqlDB.SetMaxOpenConns(100)          // batas maximum koneksi aktif ke database
	sqlDB.SetConnMaxLifetime(time.Hour) // durasi koneksinya per 1 jam

	DB = db // db ini kan variabel pointer yang menyimpan selruuh konfigurasi database yang sudah di load, ini di simpan lagi pada DB (variabel global) agar bisa digunakan lagi ke repo, handler, seeder dan lain-lain
}
