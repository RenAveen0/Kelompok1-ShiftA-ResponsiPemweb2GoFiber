package router

import (
	"github.com/gofiber/fiber/v3"

	"perpustakaan-mini/internal/config"
	"perpustakaan-mini/internal/handler"
	"perpustakaan-mini/internal/middleware"
	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

func Setup(app *fiber.App, h *handler.Handler, cfg *config.Config) {
	api := app.Group("/api")

	api.Get("/status", func(c fiber.Ctx) error {
		return response.OK(c, "API berjalan", fiber.Map{"layanan": "perpustakaan-mini"})
	})

	auth := middleware.Autentikasi(cfg.JWTSecret)
	admin := middleware.HanyaPeran(model.PeranAdmin)

	// Autentikasi
	api.Post("/auth/registrasi", h.Registrasi)
	api.Post("/auth/login", h.Login)
	api.Get("/auth/profil", auth, h.Profil)
	api.Post("/auth/logout", auth, h.Logout)

	// Kategori: semua login boleh baca, hanya admin boleh ubah (role dicek SEBELUM handler)
	api.Get("/kategori", auth, h.ListKategori)
	api.Get("/kategori/:id", auth, h.DetailKategori)
	api.Post("/kategori", auth, admin, h.BuatKategori)
	api.Put("/kategori/:id", auth, admin, h.UbahKategori)
	api.Delete("/kategori/:id", auth, admin, h.HapusKategori)

	// Buku
	api.Get("/buku", auth, h.ListBuku)
	api.Get("/buku/:id", auth, h.DetailBuku)
	api.Post("/buku", auth, admin, h.BuatBuku)
	api.Put("/buku/:id", auth, admin, h.UbahBuku)
	api.Delete("/buku/:id", auth, admin, h.HapusBuku)

	// Peminjaman: member membuat & melihat miliknya, admin mengelola semua
	api.Get("/peminjaman", auth, h.ListPeminjaman)
	api.Get("/peminjaman/:id", auth, h.DetailPeminjaman)
	api.Post("/peminjaman", auth, h.BuatPeminjaman)
	api.Put("/peminjaman/:id", auth, admin, h.UbahPeminjaman)
	api.Delete("/peminjaman/:id", auth, admin, h.HapusPeminjaman)
}
