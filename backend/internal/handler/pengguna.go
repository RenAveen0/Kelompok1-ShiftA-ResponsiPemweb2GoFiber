package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

var errPinjamAktif = errors.New("pengguna masih memiliki pinjaman aktif")

// Manajemen akun pengguna (khusus admin). Berbeda dengan registrasi publik,
// admin boleh menentukan peran akun yang dibuat atau diubah.
type BuatPenggunaRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	Password string `json:"password" validate:"required,min=6,max=72"`
	Peran    string `json:"peran" validate:"required,oneof=admin member"`
}

type UbahPenggunaRequest struct {
	Nama  string `json:"nama" validate:"required,min=3,max=100"`
	Email string `json:"email" validate:"required,email,max=150"`
	// Kosong = kata sandi tidak diubah.
	Password string `json:"password" validate:"omitempty,min=6,max=72"`
	Peran    string `json:"peran" validate:"required,oneof=admin member"`
}

func (h *Handler) emailTerpakai(email string, kecualiID uint) bool {
	var n int64
	h.DB.Model(&model.User{}).Where("LOWER(email) = ? AND id <> ?", email, kecualiID).Count(&n)
	return n > 0
}

// ListPengguna: ?page=&limit=&q= (nama/email) &peran=
func (h *Handler) ListPengguna(c fiber.Ctx) error {
	page, limit, offset := pagination(c)
	q := h.DB.Model(&model.User{})
	if s := strings.ToLower(strings.TrimSpace(c.Query("q"))); s != "" {
		like := "%" + s + "%"
		q = q.Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", like, like)
	}
	if p := c.Query("peran"); p != "" {
		q = q.Where("peran = ?", p)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return err
	}
	var data []model.User
	if err := q.Order("id ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return err
	}
	return response.List(c, data, meta(page, limit, total))
}

func (h *Handler) DetailPengguna(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var u model.User
	if err := h.DB.First(&u, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan")
		}
		return err
	}
	return response.OK(c, "", u)
}

func (h *Handler) BuatPengguna(c fiber.Ctx) error {
	var req BuatPenggunaRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if h.emailTerpakai(email, 0) {
		return response.Error(c, fiber.StatusConflict, "Email sudah terdaftar")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := model.User{Nama: strings.TrimSpace(req.Nama), Email: email, Password: string(hash), Peran: req.Peran}
	if err := h.DB.Create(&u).Error; err != nil {
		return err
	}
	return response.Created(c, "Pengguna berhasil ditambahkan", u)
}

func (h *Handler) UbahPengguna(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	var req UbahPenggunaRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	var u model.User
	if err := h.DB.First(&u, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan")
		}
		return err
	}
	// Admin tidak boleh menurunkan perannya sendiri (mencegah sistem tanpa admin).
	if uid, _ := identity(c); uid == u.ID && req.Peran != model.PeranAdmin {
		return response.Error(c, fiber.StatusConflict, "Anda tidak dapat menurunkan peran akun Anda sendiri")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if h.emailTerpakai(email, id) {
		return response.Error(c, fiber.StatusConflict, "Email sudah terdaftar")
	}
	u.Nama = strings.TrimSpace(req.Nama)
	u.Email = email
	u.Peran = req.Peran
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hash)
	}
	if err := h.DB.Save(&u).Error; err != nil {
		return err
	}
	return response.OK(c, "Pengguna berhasil diperbarui", u)
}

// HapusPengguna: tidak boleh menghapus akun sendiri atau pengguna yang masih
// meminjam buku. Riwayat peminjaman (yang sudah dikembalikan) ikut dihapus.
func (h *Handler) HapusPengguna(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	if uid, _ := identity(c); uid == id {
		return response.Error(c, fiber.StatusConflict, "Anda tidak dapat menghapus akun Anda sendiri")
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var u model.User
		if err := tx.First(&u, id).Error; err != nil {
			return err
		}
		var aktif int64
		if err := tx.Model(&model.Peminjaman{}).Where("user_id = ? AND status = ?", id, model.StatusDipinjam).Count(&aktif).Error; err != nil {
			return err
		}
		if aktif > 0 {
			return errPinjamAktif
		}
		if err := tx.Where("user_id = ?", id).Delete(&model.Peminjaman{}).Error; err != nil {
			return err
		}
		return tx.Delete(&u).Error
	})
	if err != nil {
		switch {
		case notFound(err):
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan")
		case errors.Is(err, errPinjamAktif):
			return response.Error(c, fiber.StatusConflict, "Pengguna masih memiliki pinjaman aktif, kembalikan bukunya dahulu")
		}
		return err
	}
	return response.OK(c, "Pengguna berhasil dihapus", nil)
}
