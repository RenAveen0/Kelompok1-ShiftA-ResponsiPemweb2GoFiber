package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"

	"perpustakaan-mini/internal/response"
)

type Claims struct {
	Peran string `json:"peran"`
	jwt.RegisteredClaims
}

// Autentikasi memeriksa header Authorization: Bearer <token>.
func Autentikasi(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		parts := strings.SplitN(c.Get("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak ditemukan, silakan login")
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		if err != nil || !token.Valid {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		}

		id, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak valid")
		}

		c.Locals("user_id", uint(id))
		c.Locals("peran", claims.Peran)
		return c.Next()
	}
}

// HanyaPeran membatasi akses berdasarkan role. Pasang SEBELUM handler.
func HanyaPeran(peran ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		current, _ := c.Locals("peran").(string)
		for _, p := range peran {
			if p == current {
				return c.Next()
			}
		}
		return response.Error(c, fiber.StatusForbidden, "Anda tidak memiliki hak akses untuk aksi ini")
	}
}
