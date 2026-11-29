package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DBDriver    string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	DBDSN       string
	JWTSecret   string
	JWTExpire   int
	CORSOrigins []string
	LoginRateMax int
	AdminNama   string
	AdminEmail  string
	AdminPass   string
	SeedDemo    bool
}

func get(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	// .env hanya untuk lokal; di hosting variabel dibaca dari environment.
	_ = godotenv.Load()

	expire, err := strconv.Atoi(get("JWT_EXPIRE_HOURS", "24"))
	if err != nil || expire < 1 {
		expire = 24
	}

	origins := []string{}
	for _, o := range strings.Split(get("CORS_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, strings.TrimRight(o, "/"))
		}
	}

	rate, err := strconv.Atoi(get("LOGIN_RATE_MAX", "20"))
	if err != nil || rate < 1 {
		rate = 20
	}

	cfg := &Config{
		LoginRateMax: rate,
		// PORT (hosting) diprioritaskan, lalu APP_PORT (lokal)
		Port:        get("PORT", get("APP_PORT", "3000")),
		DBDriver:    strings.ToLower(get("DB_DRIVER", "mysql")),
		DBHost:      get("DB_HOST", "127.0.0.1"),
		DBPort:      get("DB_PORT", "3306"),
		DBUser:      get("DB_USER", "root"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DBName:      get("DB_NAME", "perpustakaan"),
		DBSSLMode:   get("DB_SSLMODE", "disable"),
		DBDSN:       get("DB_DSN", ""),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTExpire:   expire,
		CORSOrigins: origins,
		AdminNama:   get("ADMIN_NAMA", "Admin Perpustakaan"),
		AdminEmail:  get("ADMIN_EMAIL", "admin@perpus.test"),
		AdminPass:   os.Getenv("ADMIN_PASSWORD"),
		// Data demo (akun uji + katalog contoh) dibuat otomatis kecuali SEED_DEMO=false
		SeedDemo: !strings.EqualFold(get("SEED_DEMO", "true"), "false") && get("SEED_DEMO", "true") != "0",
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi dan minimal 32 karakter (contoh: openssl rand -hex 32)")
	}
	return cfg
}
