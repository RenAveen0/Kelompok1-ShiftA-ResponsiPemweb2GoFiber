package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/config"
	"perpustakaan-mini/internal/response"
	"perpustakaan-mini/internal/validation"
)

type Handler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func New(db *gorm.DB, cfg *config.Config) *Handler {
	return &Handler{DB: db, Cfg: cfg}
}

// parse: bind JSON lalu validasi. Jika gagal, respons sudah dikirim dan ok=false.
func parse(c fiber.Ctx, dst any) (ok bool, err error) {
	if e := c.Bind().Body(dst); e != nil {
		return false, response.Error(c, fiber.StatusBadRequest, "Format data tidak valid (harus JSON)")
	}
	if errs := validation.Struct(dst); errs != nil {
		return false, response.Validation(c, errs)
	}
	return true, nil
}

func paramID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}
	return uint(id), nil
}

func identity(c fiber.Ctx) (uint, string) {
	id, _ := c.Locals("user_id").(uint)
	peran, _ := c.Locals("peran").(string)
	return id, peran
}

func notFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

// pagination membaca ?page=&limit= (default 1 dan 10, maksimal 100).
func pagination(c fiber.Ctx) (page, limit, offset int) {
	page, _ = strconv.Atoi(c.Query("page", "1"))
	limit, _ = strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit, (page - 1) * limit
}

func meta(page, limit int, total int64) response.Meta {
	pages := int((total + int64(limit) - 1) / int64(limit))
	return response.Meta{Halaman: page, Batas: limit, Total: total, TotalHalaman: pages}
}
