package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

type KategoriRequest struct {
	Nama      string `json:"nama" validate:"required,min=2,max=100"`
	Deskripsi string `json:"deskripsi" validate:"max=255"`
}

func (h *Handler) ListKategori(c fiber.Ctx) error {
	page, limit, offset := pagination(c)
	q := h.DB.Model(&model.Kategori{})
	if s := strings.ToLower(strings.TrimSpace(c.Query("q"))); s != "" {
		q = q.Where("LOWER(nama) LIKE ?", "%"+s+"%")
	}
	var total int64
	q.Count(&total)

	var data []model.Kategori
	if err := q.Order("nama ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return err
	}
	return response.List(c, data, meta(page, limit, total))
}

func (h *Handler) DetailKategori(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var k model.Kategori
	if err := h.DB.First(&k, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Kategori tidak ditemukan")
		}
		return err
	}
	return response.OK(c, "", k)
}

func (h *Handler) BuatKategori(c fiber.Ctx) error {
	var req KategoriRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	nama := strings.TrimSpace(req.Nama)
	var n int64
	h.DB.Model(&model.Kategori{}).Where("LOWER(nama) = ?", strings.ToLower(nama)).Count(&n)
	if n > 0 {
		return response.Error(c, fiber.StatusConflict, "Nama kategori sudah ada")
	}
	k := model.Kategori{Nama: nama, Deskripsi: strings.TrimSpace(req.Deskripsi)}
	if err := h.DB.Create(&k).Error; err != nil {
		return err
	}
	return response.Created(c, "Kategori berhasil ditambahkan", k)
}

func (h *Handler) UbahKategori(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req KategoriRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	var k model.Kategori
	if err := h.DB.First(&k, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Kategori tidak ditemukan")
		}
		return err
	}
	nama := strings.TrimSpace(req.Nama)
	var n int64
	h.DB.Model(&model.Kategori{}).Where("LOWER(nama) = ? AND id <> ?", strings.ToLower(nama), id).Count(&n)
	if n > 0 {
		return response.Error(c, fiber.StatusConflict, "Nama kategori sudah ada")
	}
	k.Nama = nama
	k.Deskripsi = strings.TrimSpace(req.Deskripsi)
	if err := h.DB.Save(&k).Error; err != nil {
		return err
	}
	return response.OK(c, "Kategori berhasil diperbarui", k)
}

func (h *Handler) HapusKategori(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var k model.Kategori
	if err := h.DB.First(&k, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Kategori tidak ditemukan")
		}
		return err
	}
	var n int64
	h.DB.Model(&model.Buku{}).Where("kategori_id = ?", id).Count(&n)
	if n > 0 {
		return response.Error(c, fiber.StatusConflict, "Kategori masih dipakai oleh buku, pindahkan atau hapus bukunya dahulu")
	}
	if err := h.DB.Delete(&k).Error; err != nil {
		return err
	}
	return response.OK(c, "Kategori berhasil dihapus", nil)
}
