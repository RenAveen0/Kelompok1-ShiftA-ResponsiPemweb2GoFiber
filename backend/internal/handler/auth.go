package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"perpustakaan-mini/internal/middleware"
	"perpustakaan-mini/internal/model"
	"perpustakaan-mini/internal/response"
)

type RegistrasiRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	Password string `json:"password" validate:"required,min=6,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *Handler) Registrasi(c fiber.Ctx) error {
	var req RegistrasiRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var count int64
	h.DB.Model(&model.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return response.Error(c, fiber.StatusConflict, "Email sudah terdaftar")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Peran SELALU member pada registrasi publik (client tidak bisa memilih admin).
	user := model.User{Nama: strings.TrimSpace(req.Nama), Email: email, Password: string(hash), Peran: model.PeranMember}
	if err := h.DB.Create(&user).Error; err != nil {
		return err
	}
	return response.Created(c, "Registrasi berhasil, silakan login", user)
}

func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if ok, err := parse(c, &req); !ok {
		return err
	}

	var user model.User
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := h.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusUnauthorized, "Email atau kata sandi salah")
		}
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return response.Error(c, fiber.StatusUnauthorized, "Email atau kata sandi salah")
	}

	now := time.Now()
	claims := middleware.Claims{
		Peran: user.Peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(h.Cfg.JWTExpire) * time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		return err
	}
	return response.OK(c, "Login berhasil", fiber.Map{"token": token, "user": user})
}

func (h *Handler) Profil(c fiber.Ctx) error {
	id, _ := identity(c)
	var user model.User
	if err := h.DB.First(&user, id).Error; err != nil {
		if notFound(err) {
			return response.Error(c, fiber.StatusUnauthorized, "Akun tidak ditemukan")
		}
		return err
	}
	return response.OK(c, "", user)
}

// Logout stateless: token dihapus di frontend.
func (h *Handler) Logout(c fiber.Ctx) error {
	return response.OK(c, "Logout berhasil, hapus token di sisi klien", nil)
}
