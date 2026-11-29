package main

import (
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/config"
	"perpustakaan-mini/internal/handler"
	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
	"perpustakaan-mini/internal/router"
)

func main() {
	cfg := config.Load()
	db := config.ConnectDB(cfg)

	if err := db.AutoMigrate(&model.User{}, &model.Kategori{}, &model.Buku{}, &model.Peminjaman{}); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}
	seedAdmin(db, cfg)

	app := fiber.New(fiber.Config{
		AppName: "Perpustakaan Mini",
		// Error handler global: detail error internal tidak dikirim ke klien.
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			pesan := "Terjadi kesalahan pada server"
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
				if code < 500 {
					pesan = fe.Message
				}
			}
			if code >= 500 {
				log.Printf("ERROR %s %s: %v", c.Method(), c.Path(), err)
			}
			return response.Error(c, code, pesan)
		},
	})

	app.Use(recoverer.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	h := handler.New(db, cfg)
	router.Setup(app, h, cfg)

	log.Printf("server berjalan di port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

// seedAdmin membuat akun admin awal dari environment jika belum ada.
func seedAdmin(db *gorm.DB, cfg *config.Config) {
	if cfg.AdminEmail == "" || cfg.AdminPass == "" {
		return
	}
	email := strings.ToLower(cfg.AdminEmail)
	var n int64
	db.Model(&model.User{}).Where("email = ?", email).Count(&n)
	if n > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("gagal membuat hash admin: %v", err)
	}
	admin := model.User{Nama: cfg.AdminNama, Email: email, Password: string(hash), Peran: model.PeranAdmin}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("gagal membuat admin: %v", err)
	}
	log.Printf("akun admin dibuat: %s", email)
}
