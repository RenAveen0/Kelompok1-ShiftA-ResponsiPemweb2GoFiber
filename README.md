# Perpustakaan Mini

Aplikasi web full-stack untuk mengelola katalog buku dan peminjaman perpustakaan skala kecil.
Backend RESTful API **Go Fiber v3 + GORM**, autentikasi **JWT**, frontend HTML/CSS/JavaScript.

## Anggota dan Job Desk

| Nama | NIM | Job desk | Endpoint / halaman yang dikerjakan |
|------|-----|----------|-------------------------------------|
| Mohammad Zulfan Ramadhan | H1H024008 | Autentikasi, middleware (JWT, role), config, validasi, error handler global, pembatasan laju login, unit test middleware/validasi (`model/user.go`) | `/api/auth/*`, `login.html`, `register.html` |
| Hana Nur Fathiyyah | H1H024017 | CRUD Kategori (`model/kategori.go`), dashboard statistik (`handler/statistik.go`), `openapi.yaml` | `/api/kategori`, `/api/statistik`, `kategori.html`, `index.html` |
| Febrian Theopilus Purba | H1H024011 | CRUD Buku (`model/buku.go`, relasi Preload, pagination, pencarian, filter, pengurutan, filter ketersediaan) | `/api/buku`, `buku.html` |
| Nursyafika | H1H024023 | CRUD Peminjaman (`model/peminjaman.go`, transaksi stok atomik, batas pinjam per pengguna, denda keterlambatan, perpanjangan, unit test model) | `/api/peminjaman`, `/api/peminjaman/:id/perpanjang`, `peminjaman.html` |
| **Bersama** (semua anggota) | - | Manajemen akun pengguna oleh admin (`handler/pengguna.go`), data dummy dan akun uji otomatis (`internal/seed`), integrasi frontend-backend, deployment, dan README | `/api/pengguna/*`, `pengguna.html` |

## Fitur

- Katalog buku dengan pencarian, filter kategori, filter "hanya tersedia", pengurutan, dan pagination.
- Peminjaman dengan **stok atomik** (tidak bisa minus saat dipinjam bersamaan), **maksimal 3 pinjaman aktif** per pengguna, tidak bisa meminjam bila ada pinjaman terlambat, dan tidak bisa meminjam buku yang sama dua kali.
- **Denda keterlambatan** Rp1.000/hari (dibulatkan ke atas), dihitung otomatis di respons API.
- **Perpanjangan** 7 hari, maksimal 2 kali, hanya jika belum terlambat.
- **Dashboard statistik** (`GET /api/statistik`): total buku/kategori/stok, pinjaman aktif, terlambat, buku per kategori, buku terpopuler, dan jatuh tempo terdekat.
- **Dua role**: `admin` dan `pengguna` (disimpan sebagai `member`). Admin mengelola katalog, semua peminjaman, dan akun pengguna; pengguna mencari buku dan meminjam atas nama sendiri.
- **Manajemen akun pengguna (admin)**: tambah, ubah (nama, email, peran, reset kata sandi), cari/filter, dan hapus akun. Admin tidak bisa menghapus atau menurunkan peran akunnya sendiri, dan pengguna yang masih meminjam buku tidak bisa dihapus.
- **Data dummy otomatis**: akun uji, 5 kategori, 15 buku, dan 11 riwayat peminjaman dibuat sendiri saat backend pertama kali jalan (lihat [Akun Uji](#akun-uji-khusus-demo)).
- Nilai tambah dari PDF: `go test`, `openapi.yaml`, dan pembatasan laju pada login.

## Teknologi

Go + Fiber v3, GORM (MySQL/MariaDB atau PostgreSQL), go-playground/validator, golang-jwt/jwt v5, bcrypt, HTML/CSS/JavaScript.

## Struktur

```
backend/
  cmd/api/main.go           titik masuk, middleware global, error handler
  internal/config           environment variable + koneksi database
  internal/model            user.go, kategori.go, buku.go, peminjaman.go
  internal/handler          auth, pengguna, kategori, buku, peminjaman, statistik
  internal/middleware       Autentikasi (JWT) dan HanyaPeran (role)
  internal/router           daftar route
  internal/response         format respons konsisten
  internal/validation       validator + pesan bahasa Indonesia
  internal/seed             akun uji + data dummy otomatis
frontend/                   halaman statis (tanpa build): login, register, index, kategori, buku, peminjaman, pengguna
```

## Cara Menjalankan (lokal)

Panduan ini memakai **dua terminal PowerShell** (Windows), satu untuk backend dan satu untuk frontend.

**Prasyarat:** Go 1.25 atau lebih baru, MySQL/MariaDB yang sedang berjalan (XAMPP/Laragon juga bisa), Python 3, dan koneksi internet (untuk mengunduh dependensi Go dan Google Fonts).

Buat dulu database kosong bernama `perpustakaan` (misalnya lewat phpMyAdmin atau `CREATE DATABASE perpustakaan;`). Tabel dibuat otomatis oleh aplikasi.

### Terminal 1: Backend

```powershell
cd backend
Copy-Item .env.example .env
code .env
```

Di `.env`, isi `JWT_SECRET` (wajib, minimal 32 karakter) dan `DB_PASSWORD` (kosongkan jika MySQL tanpa kata sandi). Nilai lainnya sudah cocok untuk lokal. Untuk membuat `JWT_SECRET` acak, jalankan perintah ini di PowerShell lalu salin hasilnya ke `.env`:

```powershell
-join ((48..57)+(97..122) | Get-Random -Count 36 | ForEach-Object {[char]$_})
```

Lalu unduh dependensi dan jalankan server:

```powershell
go mod tidy
go run ./cmd/api
```

Pada jalan pertama, terminal menampilkan log seperti berikut (akun dan data dummy dibuat otomatis):

```
akun admin dibuat: admin@perpus.test
akun demo dibuat: user@perpus.test
...
data demo dibuat: 5 kategori, 15 buku, 11 peminjaman
server berjalan di port 3000
```

Biarkan terminal ini tetap terbuka. Opsional: `go test ./...` untuk menjalankan unit test.

### Terminal 2: Frontend

Dari folder utama proyek (`perpustakaan-mini`):

```powershell
cd frontend
python -m http.server 5500
```

Buka **http://localhost:5500** di browser lalu login dengan salah satu akun di bawah. Gunakan port **5500** (sudah terdaftar di `CORS_ORIGINS`) dan jangan membuka file HTML dengan klik dua kali (`file://`), karena request ke API akan diblokir CORS. `API_URL` di `frontend/js/config.js` sudah mengarah ke `http://localhost:3000/api`.

### Masalah yang sering muncul

| Gejala | Solusi |
|--------|--------|
| `JWT_SECRET wajib diisi dan minimal 32 karakter` | `.env` belum dibuat atau `JWT_SECRET` kosong/kurang dari 32 karakter. |
| `gagal terhubung ke database` | MySQL belum menyala, database `perpustakaan` belum dibuat, atau `DB_PASSWORD` salah. |
| Browser menampilkan error CORS atau "Tidak dapat terhubung ke server" | Backend belum jalan, atau frontend tidak dibuka lewat `http://localhost:5500`. Restart backend setelah mengubah `.env`. |
| Akun demo tidak muncul | Pastikan `SEED_DEMO=true` di `.env`. Akun dibuat saat server dijalankan, bukan saat `go mod tidy`. |

## URL Deployment

- Frontend: _isi URL_
- Backend: _isi URL_ (cek `GET /api/status`)
- Video presentasi: _isi tautan YouTube_

## Akun Uji (khusus demo)

Semua akun di bawah dibuat otomatis saat backend pertama kali dijalankan (selama `SEED_DEMO=true`), jadi langsung bisa dipakai untuk login.

| Role | Nama | Email | Kata sandi |
|------|------|-------|------------|
| admin | Admin Perpustakaan | `admin@perpus.test` | `Admin123!` |
| pengguna | Pengguna Demo | `user@perpus.test` | `User123!` |
| pengguna | Budi Santoso | `budi@perpus.test` | `User123!` |
| pengguna | Siti Aminah | `siti@perpus.test` | `User123!` |
| pengguna | Rina Marlina | `rina@perpus.test` | `User123!` |
| pengguna | Dimas Prakoso | `dimas@perpus.test` | `User123!` |

Kata sandi admin bisa diganti lewat `ADMIN_PASSWORD` di `.env` sebelum jalan pertama.

### Data dummy

- **5 kategori**: Fiksi, Teknologi, Sains, Sejarah, Pengembangan Diri.
- **15 buku** (cukup untuk melihat pagination), salah satunya (*Cantik Itu Luka*) stoknya 0 karena sedang dipinjam.
- **11 peminjaman** yang tanggalnya dihitung dari waktu server dijalankan:
  - `user@perpus.test` punya 2 pinjaman aktif dan 1 riwayat selesai (masih bisa meminjam 1 buku lagi).
  - `budi@perpus.test` punya pinjaman **terlambat** (contoh denda) dan riwayat pengembalian terlambat.
  - `siti@perpus.test` punya pinjaman yang sudah diperpanjang satu kali.
  - `rina@perpus.test` punya pinjaman yang jatuh tempo besok.
- Data dummy hanya dibuat jika tabel kategori, buku, dan peminjaman masih kosong, jadi data yang sudah Anda ubah atau hapus tidak dikembalikan. Untuk mengulang dari awal, kosongkan/drop database lalu jalankan ulang backend. Set `SEED_DEMO=false` untuk mematikan fitur ini.

## Dokumentasi API

Semua respons: `{ "sukses": bool, "pesan": "...", "data": ..., "meta": ..., "errors": {...} }`.
Header terproteksi: `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan | Auth | Role |
|--------|----------|------------|------|------|
| GET | /api/status | Cek API hidup | Tidak | - |
| POST | /api/auth/registrasi | Daftar (selalu role pengguna/`member`) | Tidak | - |
| POST | /api/auth/login | Login, mengembalikan JWT | Tidak | - |
| GET | /api/auth/profil | Profil pengguna login | Ya | semua |
| POST | /api/auth/logout | Logout (token dihapus di klien) | Ya | semua |
| GET | /api/statistik | Ringkasan dashboard | Ya | semua |
| GET | /api/pengguna | Daftar akun (`page`, `limit`, `q` nama/email, `peran`) | Ya | admin |
| GET | /api/pengguna/:id | Detail akun | Ya | admin |
| POST | /api/pengguna | Tambah akun dengan peran pilihan (`nama`, `email`, `password`, `peran`) | Ya | admin |
| PUT | /api/pengguna/:id | Ubah nama, email, peran, atau kata sandi (kosong = tidak diubah) | Ya | admin |
| DELETE | /api/pengguna/:id | Hapus akun (409 jika akun sendiri atau masih punya pinjaman aktif) | Ya | admin |
| GET | /api/kategori | Daftar kategori (`page`, `limit`, `q`) | Ya | semua |
| GET | /api/kategori/:id | Detail kategori | Ya | semua |
| POST | /api/kategori | Tambah kategori | Ya | admin |
| PUT | /api/kategori/:id | Ubah kategori | Ya | admin |
| DELETE | /api/kategori/:id | Hapus kategori (409 jika masih dipakai buku) | Ya | admin |
| GET | /api/buku | Daftar buku + kategori (`page`, `limit`, `q`, `kategori_id`, `tersedia`, `sort`, `order`) | Ya | semua |
| GET | /api/buku/:id | Detail buku | Ya | semua |
| POST | /api/buku | Tambah buku | Ya | admin |
| PUT | /api/buku/:id | Ubah buku | Ya | admin |
| DELETE | /api/buku/:id | Hapus buku | Ya | admin |
| GET | /api/peminjaman | Daftar peminjaman (admin: semua, member: milik sendiri; `page`, `limit`, `status`, `terlambat`); respons memuat `terlambat`, `hari_terlambat`, `denda` | Ya | semua |
| GET | /api/peminjaman/:id | Detail peminjaman (member hanya miliknya, selain itu 403) | Ya | semua |
| POST | /api/peminjaman | Pinjam buku (`buku_id`, `durasi_hari`), stok berkurang | Ya | semua |
| POST | /api/peminjaman/:id/perpanjang | Perpanjang 7 hari (maks 2x, belum terlambat) | Ya | pemilik / admin |
| PUT | /api/peminjaman/:id | Ubah status/catatan (stok disesuaikan) | Ya | admin |
| DELETE | /api/peminjaman/:id | Hapus peminjaman | Ya | admin |

Kode status: 200, 201, 400, 401, 403, 404, 409, 422, 429, 500.

Spesifikasi lengkap: [`backend/openapi.yaml`](backend/openapi.yaml) (bisa dibuka di editor.swagger.io).

## Catatan Deployment

- Di belakang reverse proxy (Nginx/Caddy), semua request bisa terlihat berasal dari satu IP sehingga batas login berlaku bersama; naikkan `LOGIN_RATE_MAX` bila perlu.
- Kolom baru `peminjaman.perpanjangan` ditambahkan otomatis oleh AutoMigrate (data lama tetap aman, nilai awal 0).

## Catatan Keamanan

- Kata sandi disimpan sebagai hash bcrypt dan tidak pernah ada di respons (`json:"-"`).
- `HanyaPeran(...)` dipasang **sebelum** handler pada setiap route.
- Registrasi publik selalu menghasilkan role `member`; hanya admin yang bisa membuat atau mengubah peran lewat `/api/pengguna`.
- Peran ada di dalam JWT, jadi perubahan peran baru berlaku setelah pengguna itu login ulang (token berlaku `JWT_EXPIRE_HOURS`, default 24 jam).
- Pada deployment sungguhan, ganti kata sandi akun demo atau set `SEED_DEMO=false` setelah akun admin dibuat.
- `.env` tidak di-commit (lihat `.gitignore`); gunakan `.env.example`.
