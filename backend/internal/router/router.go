package router

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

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
	// Pembatasan laju login (per IP) untuk menghambat tebak kata sandi.
	loginLimit := limiter.New(limiter.Config{
		Max:        cfg.LoginRateMax,
		Expiration: time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return response.Error(c, fiber.StatusTooManyRequests, "Terlalu banyak percobaan login, coba lagi sebentar lagi")
		},
	})
	api.Post("/auth/login", loginLimit, h.Login)
	api.Get("/auth/profil", auth, h.Profil)
	api.Post("/auth/logout", auth, h.Logout)

	// Statistik dashboard (semua pengguna login)
	api.Get("/statistik", auth, h.Statistik)

	// Manajemen akun pengguna: khusus admin (role dicek SEBELUM handler)
	api.Get("/pengguna", auth, admin, h.ListPengguna)
	api.Get("/pengguna/:id", auth, admin, h.DetailPengguna)
	api.Post("/pengguna", auth, admin, h.BuatPengguna)
	api.Put("/pengguna/:id", auth, admin, h.UbahPengguna)
	api.Delete("/pengguna/:id", auth, admin, h.HapusPengguna)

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
	api.Post("/peminjaman/:id/perpanjang", auth, h.PerpanjangPeminjaman)
	api.Put("/peminjaman/:id", auth, admin, h.UbahPeminjaman)
	api.Delete("/peminjaman/:id", auth, admin, h.HapusPeminjaman)
}
