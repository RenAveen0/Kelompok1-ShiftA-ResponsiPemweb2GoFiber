package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

var (
	errStokHabis     = errors.New("stok habis")
	errBatasPinjam   = errors.New("batas pinjam aktif tercapai")
	errAdaTerlambat  = errors.New("ada pinjaman terlambat")
	errSudahDipinjam = errors.New("buku sudah dipinjam pengguna ini")
)

type PinjamRequest struct {
	BukuID     uint `json:"buku_id" validate:"required,gt=0"`
	DurasiHari int  `json:"durasi_hari" validate:"required,gte=1,lte=30"`
}

type UbahPinjamRequest struct {
	Status  string `json:"status" validate:"required,oneof=dipinjam dikembalikan"`
	Catatan string `json:"catatan" validate:"max=255"`
}

func (h *Handler) preloadPinjam(db *gorm.DB) *gorm.DB {
	return db.Preload("User").Preload("Buku").Preload("Buku.Kategori")
}

func hitungSemua(list []model.Peminjaman) {
	now := time.Now()
	for i := range list {
		list[i].Hitung(now)
	}
}

// ListPeminjaman: admin melihat semua, member hanya miliknya.
// Filter: ?status=, ?terlambat=true. Ada pagination.
func (h *Handler) ListPeminjaman(c fiber.Ctx) error {
	uid, peran := identity(c)
	page, limit, offset := pagination(c)

	q := h.DB.Model(&model.Peminjaman{})
	if peran != model.PeranAdmin {
		q = q.Where("user_id = ?", uid)
	}
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if c.Query("terlambat") == "true" {
		q = q.Where("status = ? AND jatuh_tempo < ?", model.StatusDipinjam, time.Now())
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return err
	}
	var data []model.Peminjaman
	if err := h.preloadPinjam(q).Order("id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return err
	}
	hitungSemua(data)
	return response.List(c, data, meta(page, limit, total))
}

func (h *Handler) DetailPeminjaman(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	uid, peran := identity(c)
	var p model.Peminjaman
	if err := h.preloadPinjam(h.DB).First(&p, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
		}
		return err
	}
	if peran != model.PeranAdmin && p.UserID != uid {
		return response.Error(c, fiber.StatusForbidden, "Anda tidak berhak melihat data ini")
	}
	p.Hitung(time.Now())
	return response.OK(c, "", p)
}

func (h *Handler) BuatPeminjaman(c fiber.Ctx) error {
	var req PinjamRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	uid, _ := identity(c)

	var p model.Peminjaman
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var b model.Buku
		if err := tx.First(&b, req.BukuID).Error; err != nil {
			return err
		}
		aktif := tx.Model(&model.Peminjaman{}).Where("user_id = ? AND status = ?", uid, model.StatusDipinjam)

		var n int64
		if err := aktif.Session(&gorm.Session{}).Count(&n).Error; err != nil {
			return err
		}
		if n >= model.MaksPinjamAktif {
			return errBatasPinjam
		}
		if err := aktif.Session(&gorm.Session{}).Where("jatuh_tempo < ?", time.Now()).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errAdaTerlambat
		}
		if err := aktif.Session(&gorm.Session{}).Where("buku_id = ?", b.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errSudahDipinjam
		}

		// Pengurangan stok atomik: gagal (0 baris) bila stok sudah habis.
		res := tx.Model(&model.Buku{}).Where("id = ? AND stok > 0", b.ID).
			Update("stok", gorm.Expr("stok - 1"))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errStokHabis
		}
		now := time.Now()
		p = model.Peminjaman{
			UserID: uid, BukuID: b.ID, TanggalPinjam: now,
			JatuhTempo: now.AddDate(0, 0, req.DurasiHari), Status: model.StatusDipinjam,
		}
		return tx.Create(&p).Error
	})
	if err != nil {
		switch {
		case notFound(err):
			return response.Validation(c, map[string]string{"buku_id": "buku tidak ditemukan"})
		case errors.Is(err, errStokHabis):
			return response.Error(c, fiber.StatusConflict, "Stok buku habis")
		case errors.Is(err, errBatasPinjam):
			return response.Error(c, fiber.StatusConflict, "Batas pinjaman aktif tercapai (maksimal 3 buku)")
		case errors.Is(err, errAdaTerlambat):
			return response.Error(c, fiber.StatusConflict, "Anda memiliki pinjaman terlambat, kembalikan dahulu sebelum meminjam lagi")
		case errors.Is(err, errSudahDipinjam):
			return response.Error(c, fiber.StatusConflict, "Anda sedang meminjam buku ini")
		}
		return err
	}
	h.preloadPinjam(h.DB).First(&p, p.ID)
	p.Hitung(time.Now())
	return response.Created(c, "Peminjaman berhasil dicatat", p)
}

// PerpanjangPeminjaman: pemilik (atau admin) menambah masa pinjam.
// Syarat: masih dipinjam, belum terlambat, belum melewati batas perpanjangan.
func (h *Handler) PerpanjangPeminjaman(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	uid, peran := identity(c)
	var p model.Peminjaman
	if err := h.DB.First(&p, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
		}
		return err
	}
	if peran != model.PeranAdmin && p.UserID != uid {
		return response.Error(c, fiber.StatusForbidden, "Anda tidak berhak mengubah data ini")
	}
	switch {
	case p.Status != model.StatusDipinjam:
		return response.Error(c, fiber.StatusConflict, "Buku sudah dikembalikan, tidak dapat diperpanjang")
	case time.Now().After(p.JatuhTempo):
		return response.Error(c, fiber.StatusConflict, "Peminjaman sudah terlambat, kembalikan buku terlebih dahulu")
	case p.Perpanjangan >= model.MaksPerpanjangan:
		return response.Error(c, fiber.StatusConflict, "Batas perpanjangan sudah tercapai (maksimal 2 kali)")
	}
	p.JatuhTempo = p.JatuhTempo.AddDate(0, 0, model.HariPerpanjangan)
	p.Perpanjangan++
	if err := h.DB.Save(&p).Error; err != nil {
		return err
	}
	h.preloadPinjam(h.DB).First(&p, p.ID)
	p.Hitung(time.Now())
	return response.OK(c, "Peminjaman diperpanjang 7 hari", p)
}

// UbahPeminjaman (admin): ubah status dipinjam <-> dikembalikan, stok ikut disesuaikan.
func (h *Handler) UbahPeminjaman(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req UbahPinjamRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}

	var p model.Peminjaman
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&p, id).Error; err != nil {
			return err
		}
		if p.Status != req.Status {
			if req.Status == model.StatusDikembalikan {
				now := time.Now()
				p.TanggalKembali = &now
				if err := tx.Model(&model.Buku{}).Where("id = ?", p.BukuID).
					Update("stok", gorm.Expr("stok + 1")).Error; err != nil {
					return err
				}
			} else {
				res := tx.Model(&model.Buku{}).Where("id = ? AND stok > 0", p.BukuID).
					Update("stok", gorm.Expr("stok - 1"))
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected == 0 {
					return errStokHabis
				}
				p.TanggalKembali = nil
			}
			p.Status = req.Status
		}
		p.Catatan = strings.TrimSpace(req.Catatan)
		p.User, p.Buku = nil, nil
		return tx.Save(&p).Error
	})
	if err != nil {
		switch {
		case notFound(err):
			return response.Error(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
		case errors.Is(err, errStokHabis):
			return response.Error(c, fiber.StatusConflict, "Stok buku habis, tidak dapat membuka kembali peminjaman")
		}
		return err
	}
	h.preloadPinjam(h.DB).First(&p, p.ID)
	p.Hitung(time.Now())
	return response.OK(c, "Peminjaman berhasil diperbarui", p)
}

// HapusPeminjaman (admin): jika masih dipinjam, stok dikembalikan.
func (h *Handler) HapusPeminjaman(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var p model.Peminjaman
		if err := tx.First(&p, id).Error; err != nil {
			return err
		}
		if p.Status == model.StatusDipinjam {
			if err := tx.Model(&model.Buku{}).Where("id = ?", p.BukuID).
				Update("stok", gorm.Expr("stok + 1")).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&p).Error
	})
	if err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
		}
		return err
	}
	return response.OK(c, "Data peminjaman berhasil dihapus", nil)
}
