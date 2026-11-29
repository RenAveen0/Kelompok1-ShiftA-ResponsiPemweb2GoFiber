package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "rahasia-uji-yang-cukup-panjang-1234567890"

func buatToken(t *testing.T, peran string, exp time.Duration) string {
	t.Helper()
	claims := Claims{
		Peran: peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(exp)),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func appUji() *fiber.App {
	app := fiber.New()
	// Urutan benar: autentikasi -> role -> handler
	app.Delete("/admin", Autentikasi(testSecret), HanyaPeran("admin"), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})
	return app
}

func panggil(t *testing.T, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/admin", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := appUji().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func TestTanpaTokenDitolak401(t *testing.T) {
	if got := panggil(t, ""); got != http.StatusUnauthorized {
		t.Fatalf("harus 401, dapat %d", got)
	}
}

func TestTokenKedaluwarsa401(t *testing.T) {
	if got := panggil(t, buatToken(t, "admin", -time.Hour)); got != http.StatusUnauthorized {
		t.Fatalf("harus 401, dapat %d", got)
	}
}

func TestMemberDitolak403(t *testing.T) {
	if got := panggil(t, buatToken(t, "member", time.Hour)); got != http.StatusForbidden {
		t.Fatalf("member harus 403, dapat %d", got)
	}
}

func TestAdminDiizinkan(t *testing.T) {
	if got := panggil(t, buatToken(t, "admin", time.Hour)); got != http.StatusOK {
		t.Fatalf("admin harus 200, dapat %d", got)
	}
}
