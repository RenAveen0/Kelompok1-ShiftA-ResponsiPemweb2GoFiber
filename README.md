# Perpustakaan Mini

Aplikasi web full-stack untuk mengelola katalog buku dan peminjaman perpustakaan skala kecil.
Backend RESTful API **Go Fiber v3 + GORM**, autentikasi **JWT**, frontend HTML/CSS/JavaScript.

## Anggota dan Job Desk

| Nama | NIM | Job desk | Endpoint / halaman yang dikerjakan |
|------|-----|----------|-------------------------------------|
| Anggota 1 | H1H0240x | Autentikasi, middleware (JWT, role), config, validasi, error handler global (`model/user.go`) | `/api/auth/*`, `login.html`, `register.html`, `index.html` |
| Anggota 2 | H1H0240x | CRUD Kategori (`model/kategori.go`) | `/api/kategori`, `kategori.html` |
| Anggota 3 | H1H0240x | CRUD Buku (`model/buku.go`, relasi Preload, pagination, pencarian, filter) | `/api/buku`, `buku.html` |
| Nursyafika | H1H0240023 | CRUD Peminjaman (`model/peminjaman.go`, transaksi stok, pembatasan per pengguna) | `/api/peminjaman`, `peminjaman.html` |

Deployment (backend, database, frontend) dan integrasi dikerjakan bersama.

## Teknologi

Go + Fiber v3, GORM (MySQL/MariaDB atau PostgreSQL), go-playground/validator, golang-jwt/jwt v5, bcrypt, HTML/CSS/JavaScript.

## Struktur

```
backend/
  cmd/api/main.go           titik masuk, middleware global, error handler
  internal/config           environment variable + koneksi database
  internal/model            user.go, kategori.go, buku.go, peminjaman.go
  internal/handler          auth, kategori, buku, peminjaman
  internal/middleware       Autentikasi (JWT) dan HanyaPeran (role)
  internal/router           daftar route
  internal/response         format respons konsisten
  internal/validation       validator + pesan bahasa Indonesia
frontend/                   halaman statis (tanpa build)
```

## Cara Menjalankan (lokal)

### Backend
```bash
cd backend
cp .env.example .env        # isi DB_*, JWT_SECRET (openssl rand -hex 32), ADMIN_PASSWORD
go mod tidy
go run ./cmd/api
```
Buat database kosong lebih dulu (misal `CREATE DATABASE perpustakaan;`). Tabel dibuat otomatis (AutoMigrate)
dan akun admin dibuat otomatis dari `ADMIN_EMAIL` + `ADMIN_PASSWORD` jika belum ada.

### Frontend
Edit `frontend/js/config.js` (`API_URL`), lalu sajikan folder `frontend` dengan server statis, misalnya:
```bash
cd frontend && python3 -m http.server 5500
```
Pastikan origin frontend (`http://localhost:5500`) ada di `CORS_ORIGINS` backend.

## URL Deployment

- Frontend: _isi URL_
- Backend: _isi URL_ (cek `GET /api/status`)
- Video presentasi: _isi tautan YouTube_

## Akun Uji (khusus demo)

| Role | Email | Kata sandi |
|------|-------|------------|
| admin | _isi_ | _isi_ |
| member | _isi_ | _isi_ |

## Dokumentasi API

Semua respons: `{ "sukses": bool, "pesan": "...", "data": ..., "meta": ..., "errors": {...} }`.
Header terproteksi: `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan | Auth | Role |
|--------|----------|------------|------|------|
| GET | /api/status | Cek API hidup | Tidak | - |
| POST | /api/auth/registrasi | Daftar (selalu role member) | Tidak | - |
| POST | /api/auth/login | Login, mengembalikan JWT | Tidak | - |
| GET | /api/auth/profil | Profil pengguna login | Ya | semua |
| POST | /api/auth/logout | Logout (token dihapus di klien) | Ya | semua |
| GET | /api/kategori | Daftar kategori (`page`, `limit`, `q`) | Ya | semua |
| GET | /api/kategori/:id | Detail kategori | Ya | semua |
| POST | /api/kategori | Tambah kategori | Ya | admin |
| PUT | /api/kategori/:id | Ubah kategori | Ya | admin |
| DELETE | /api/kategori/:id | Hapus kategori (409 jika masih dipakai buku) | Ya | admin |
| GET | /api/buku | Daftar buku + kategori (`page`, `limit`, `q`, `kategori_id`) | Ya | semua |
| GET | /api/buku/:id | Detail buku | Ya | semua |
| POST | /api/buku | Tambah buku | Ya | admin |
| PUT | /api/buku/:id | Ubah buku | Ya | admin |
| DELETE | /api/buku/:id | Hapus buku | Ya | admin |
| GET | /api/peminjaman | Daftar peminjaman (admin: semua, member: milik sendiri; `page`, `limit`, `status`) | Ya | semua |
| GET | /api/peminjaman/:id | Detail peminjaman (member hanya miliknya, selain itu 403) | Ya | semua |
| POST | /api/peminjaman | Pinjam buku (`buku_id`, `durasi_hari`), stok berkurang | Ya | semua |
| PUT | /api/peminjaman/:id | Ubah status/catatan (stok disesuaikan) | Ya | admin |
| DELETE | /api/peminjaman/:id | Hapus peminjaman | Ya | admin |

Kode status: 200, 201, 400, 401, 403, 404, 409, 422, 500.

## Catatan Keamanan

- Kata sandi disimpan sebagai hash bcrypt dan tidak pernah ada di respons (`json:"-"`).
- `HanyaPeran(...)` dipasang **sebelum** handler pada setiap route.
- `.env` tidak di-commit (lihat `.gitignore`); gunakan `.env.example`.
