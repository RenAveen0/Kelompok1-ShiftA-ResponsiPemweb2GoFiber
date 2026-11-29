package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

type hitungan struct {
	ID     uint
	Jumlah int64
}

// Statistik: ringkasan untuk dashboard. Angka peminjaman admin = semua, member = milik sendiri.
func (h *Handler) Statistik(c fiber.Ctx) error {
	uid, peran := identity(c)
	admin := peran == model.PeranAdmin
	now := time.Now()

	scope := func() *gorm.DB {
		q := h.DB.Model(&model.Peminjaman{})
		if !admin {
			q = q.Where("user_id = ?", uid)
		}
		return q
	}

	var totalBuku, totalKategori, totalStok, totalPinjam, aktif, telat, totalPengguna int64
	if admin {
		h.DB.Model(&model.User{}).Count(&totalPengguna)
	}
	h.DB.Model(&model.Buku{}).Count(&totalBuku)
	h.DB.Model(&model.Kategori{}).Count(&totalKategori)
	_ = h.DB.Model(&model.Buku{}).Select("COALESCE(SUM(stok),0)").Row().Scan(&totalStok)
	scope().Count(&totalPinjam)
	scope().Where("status = ?", model.StatusDipinjam).Count(&aktif)
	scope().Where("status = ? AND jatuh_tempo < ?", model.StatusDipinjam, now).Count(&telat)

	// Jumlah buku per kategori
	var ks []model.Kategori
	h.DB.Order("nama ASC").Find(&ks)
	namaKat := map[uint]string{}
	for _, k := range ks {
		namaKat[k.ID] = k.Nama
	}
	var perKat []hitungan
	h.DB.Model(&model.Buku{}).Select("kategori_id AS id, COUNT(*) AS jumlah").Group("kategori_id").Scan(&perKat)
	kategori := make([]fiber.Map, 0, len(perKat))
	for _, r := range perKat {
		kategori = append(kategori, fiber.Map{"nama": namaKat[r.ID], "jumlah": r.Jumlah})
	}

	// 5 buku paling sering dipinjam
	var top []hitungan
	h.DB.Model(&model.Peminjaman{}).Select("buku_id AS id, COUNT(*) AS jumlah").
		Group("buku_id").Order("jumlah DESC").Limit(5).Scan(&top)
	populer := make([]fiber.Map, 0, len(top))
	if len(top) > 0 {
		ids := make([]uint, 0, len(top))
		for _, r := range top {
			ids = append(ids, r.ID)
		}
		var bs []model.Buku
		h.DB.Where("id IN ?", ids).Find(&bs)
		judul := map[uint]string{}
		for _, b := range bs {
			judul[b.ID] = b.Judul
		}
		for _, r := range top {
			populer = append(populer, fiber.Map{"judul": judul[r.ID], "jumlah": r.Jumlah})
		}
	}

	// 5 pinjaman aktif dengan jatuh tempo terdekat
	var dekat []model.Peminjaman
	h.preloadPinjam(scope().Where("status = ?", model.StatusDipinjam)).
		Order("jatuh_tempo ASC").Limit(5).Find(&dekat)
	hitungSemua(dekat)

	return response.OK(c, "", fiber.Map{
		"total_buku":       totalBuku,
		"total_kategori":   totalKategori,
		"total_pengguna":   totalPengguna,
		"total_stok":       totalStok,
		"total_peminjaman": totalPinjam,
		"sedang_dipinjam":  aktif,
		"terlambat":        telat,
		"buku_per_kategori": kategori,
		"buku_populer":     populer,
		"jatuh_tempo_dekat": dekat,
	})
}
