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

var errStokHabis = errors.New("stok habis")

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

// ListPeminjaman: admin melihat semua, member hanya miliknya. Ada pagination + filter status.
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
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return err
	}
	var data []model.Peminjaman
	if err := h.preloadPinjam(q).Order("id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return err
	}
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
		if b.Stok < 1 {
			return errStokHabis
		}
		if err := tx.Model(&model.Buku{}).Where("id = ?", b.ID).
			Update("stok", gorm.Expr("stok - 1")).Error; err != nil {
			return err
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
		}
		return err
	}
	h.preloadPinjam(h.DB).First(&p, p.ID)
	return response.Created(c, "Peminjaman berhasil dicatat", p)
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
				var b model.Buku
				if err := tx.First(&b, p.BukuID).Error; err != nil {
					return err
				}
				if b.Stok < 1 {
					return errStokHabis
				}
				p.TanggalKembali = nil
				if err := tx.Model(&model.Buku{}).Where("id = ?", p.BukuID).
					Update("stok", gorm.Expr("stok - 1")).Error; err != nil {
					return err
				}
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
