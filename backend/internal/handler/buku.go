package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

type BukuRequest struct {
	Judul      string `json:"judul" validate:"required,min=2,max=200"`
	Penulis    string `json:"penulis" validate:"required,min=2,max=150"`
	Tahun      int    `json:"tahun" validate:"required,gte=1000,lte=2100"`
	Stok       *int   `json:"stok" validate:"required,gte=0,lte=10000"`
	KategoriID uint   `json:"kategori_id" validate:"required,gt=0"`
}

// ListBuku: pagination + pencarian (?q=) + filter (?kategori_id=, ?tersedia=true)
// + pengurutan (?sort=judul|penulis|tahun|stok&order=asc|desc) + Preload kategori.
func (h *Handler) ListBuku(c fiber.Ctx) error {
	page, limit, offset := pagination(c)
	q := h.DB.Model(&model.Buku{})
	if s := strings.ToLower(strings.TrimSpace(c.Query("q"))); s != "" {
		like := "%" + s + "%"
		q = q.Where("LOWER(judul) LIKE ? OR LOWER(penulis) LIKE ?", like, like)
	}
	if kid := c.Query("kategori_id"); kid != "" {
		q = q.Where("kategori_id = ?", kid)
	}
	if c.Query("tersedia") == "true" {
		q = q.Where("stok > 0")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return err
	}

	var data []model.Buku
	if err := q.Preload("Kategori").Order(urutan(c)).Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return err
	}
	return response.List(c, data, meta(page, limit, total))
}

// urutan memakai daftar putih kolom agar aman dari SQL injection.
func urutan(c fiber.Ctx) string {
	kolom := map[string]string{"judul": "judul", "penulis": "penulis", "tahun": "tahun", "stok": "stok"}
	col, ok := kolom[c.Query("sort")]
	if !ok {
		return "id DESC"
	}
	if strings.EqualFold(c.Query("order"), "desc") {
		return col + " DESC"
	}
	return col + " ASC"
}

func (h *Handler) DetailBuku(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var b model.Buku
	if err := h.DB.Preload("Kategori").First(&b, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Buku tidak ditemukan")
		}
		return err
	}
	return response.OK(c, "", b)
}

func (h *Handler) kategoriAda(id uint) bool {
	var n int64
	h.DB.Model(&model.Kategori{}).Where("id = ?", id).Count(&n)
	return n > 0
}

func (h *Handler) BuatBuku(c fiber.Ctx) error {
	var req BukuRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	if !h.kategoriAda(req.KategoriID) {
		return response.Validation(c, map[string]string{"kategori_id": "kategori tidak ditemukan"})
	}
	b := model.Buku{
		Judul: strings.TrimSpace(req.Judul), Penulis: strings.TrimSpace(req.Penulis),
		Tahun: req.Tahun, Stok: *req.Stok, KategoriID: req.KategoriID,
	}
	if err := h.DB.Create(&b).Error; err != nil {
		return err
	}
	h.DB.Preload("Kategori").First(&b, b.ID)
	return response.Created(c, "Buku berhasil ditambahkan", b)
}

func (h *Handler) UbahBuku(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req BukuRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	var b model.Buku
	if err := h.DB.First(&b, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Buku tidak ditemukan")
		}
		return err
	}
	if !h.kategoriAda(req.KategoriID) {
		return response.Validation(c, map[string]string{"kategori_id": "kategori tidak ditemukan"})
	}
	b.Judul = strings.TrimSpace(req.Judul)
	b.Penulis = strings.TrimSpace(req.Penulis)
	b.Tahun = req.Tahun
	b.Stok = *req.Stok
	b.KategoriID = req.KategoriID
	b.Kategori = nil
	if err := h.DB.Save(&b).Error; err != nil {
		return err
	}
	h.DB.Preload("Kategori").First(&b, b.ID)
	return response.OK(c, "Buku berhasil diperbarui", b)
}

func (h *Handler) HapusBuku(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var b model.Buku
	if err := h.DB.First(&b, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Buku tidak ditemukan")
		}
		return err
	}
	var n int64
	h.DB.Model(&model.Peminjaman{}).Where("buku_id = ? AND status = ?", id, model.StatusDipinjam).Count(&n)
	if n > 0 {
		return response.Error(c, fiber.StatusConflict, "Buku sedang dipinjam, tidak dapat dihapus")
	}
	var riwayat int64
	h.DB.Model(&model.Peminjaman{}).Where("buku_id = ?", id).Count(&riwayat)
	if riwayat > 0 {
		return response.Error(c, fiber.StatusConflict, "Buku memiliki riwayat peminjaman, hapus riwayatnya dahulu")
	}
	if err := h.DB.Delete(&b).Error; err != nil {
		return err
	}
	return response.OK(c, "Buku berhasil dihapus", nil)
}
