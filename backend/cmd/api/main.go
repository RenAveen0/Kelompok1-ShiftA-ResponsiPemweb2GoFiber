package main

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"

	"perpustakaan-mini/internal/config"
	"perpustakaan-mini/internal/handler"
	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
	"perpustakaan-mini/internal/router"
	"perpustakaan-mini/internal/seed"
)

func main() {
	cfg := config.Load()
	db := config.ConnectDB(cfg)

	if err := db.AutoMigrate(&model.User{}, &model.Kategori{}, &model.Buku{}, &model.Peminjaman{}); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}
	seed.Jalankan(db, cfg)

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
