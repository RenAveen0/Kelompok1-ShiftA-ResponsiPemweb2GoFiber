// Package seed mengisi akun uji dan data contoh agar aplikasi langsung bisa
// dipakai setelah dijalankan pertama kali. Aman dijalankan berulang kali.
package seed

import (
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"perpustakaan-mini/internal/config"
	"perpustakaan-mini/internal/model"
)

// Kata sandi akun demo (untuk README). Ganti/hapus akun ini pada produksi sungguhan.
const (
	AdminPassDefault = "Admin123!"
	UserPassDefault  = "User123!"
)

type akun struct{ Nama, Email, Peran string }

var penggunaDemo = []akun{
	{"Pengguna Demo", "user@perpus.test", model.PeranMember},
	{"Budi Santoso", "budi@perpus.test", model.PeranMember},
	{"Siti Aminah", "siti@perpus.test", model.PeranMember},
	{"Rina Marlina", "rina@perpus.test", model.PeranMember},
	{"Dimas Prakoso", "dimas@perpus.test", model.PeranMember},
}

type kategoriSeed struct{ Nama, Deskripsi string }

var kategoriDemo = []kategoriSeed{
	{"Fiksi", "Novel dan cerita karya sastra Indonesia maupun terjemahan."},
	{"Teknologi", "Pemrograman, rekayasa perangkat lunak, dan ilmu komputer."},
	{"Sains", "Fisika, astronomi, dan sains populer."},
	{"Sejarah", "Sejarah dunia dan sejarah Indonesia."},
	{"Pengembangan Diri", "Kebiasaan, filsafat praktis, dan produktivitas."},
}

type bukuSeed struct {
	Judul, Penulis string
	Tahun, Stok    int // Stok = total eksemplar sebelum dikurangi pinjaman aktif
	Kategori       string
}

var bukuDemo = []bukuSeed{
	{"Laskar Pelangi", "Andrea Hirata", 2005, 5, "Fiksi"},
	{"Sang Pemimpi", "Andrea Hirata", 2006, 3, "Fiksi"},
	{"Bumi Manusia", "Pramoedya Ananta Toer", 1980, 4, "Fiksi"},
	{"Cantik Itu Luka", "Eka Kurniawan", 2002, 1, "Fiksi"},
	{"Pulang", "Leila S. Chudori", 2012, 3, "Fiksi"},
	{"Negeri 5 Menara", "Ahmad Fuadi", 2009, 4, "Fiksi"},
	{"Clean Code", "Robert C. Martin", 2008, 3, "Teknologi"},
	{"The Pragmatic Programmer", "Andrew Hunt dan David Thomas", 1999, 2, "Teknologi"},
	{"Introduction to Algorithms", "Thomas H. Cormen dkk.", 2009, 2, "Teknologi"},
	{"Cosmos", "Carl Sagan", 1980, 3, "Sains"},
	{"A Brief History of Time", "Stephen Hawking", 1988, 4, "Sains"},
	{"Sapiens", "Yuval Noah Harari", 2011, 5, "Sejarah"},
	{"Sejarah Indonesia Modern", "M.C. Ricklefs", 2008, 2, "Sejarah"},
	{"Atomic Habits", "James Clear", 2018, 6, "Pengembangan Diri"},
	{"Filosofi Teras", "Henry Manampiring", 2018, 4, "Pengembangan Diri"},
}

type pinjamSeed struct {
	Email, Judul string
	HariLalu     int  // dipinjam berapa hari yang lalu
	Durasi       int  // durasi awal (hari)
	Perpanjang   int  // berapa kali sudah diperpanjang
	Selesai      bool // sudah dikembalikan
	KembaliLalu  int  // dikembalikan berapa hari yang lalu (jika Selesai)
}

// Dibuat relatif terhadap waktu sekarang agar selalu ada contoh aktif,
// segera jatuh tempo, terlambat (budi), dan sudah dikembalikan.
var pinjamDemo = []pinjamSeed{
	{"user@perpus.test", "Laskar Pelangi", 3, 14, 0, false, 0},
	{"user@perpus.test", "Clean Code", 10, 14, 0, false, 0},
	{"user@perpus.test", "Atomic Habits", 30, 14, 0, true, 20},
	{"budi@perpus.test", "Cantik Itu Luka", 20, 7, 0, false, 0}, // terlambat 13 hari
	{"budi@perpus.test", "Sapiens", 40, 7, 0, true, 30},         // dikembalikan terlambat 3 hari
	{"siti@perpus.test", "Filosofi Teras", 2, 14, 0, false, 0},
	{"siti@perpus.test", "Cosmos", 5, 7, 1, false, 0},
	{"siti@perpus.test", "Bumi Manusia", 25, 14, 0, true, 14},
	{"rina@perpus.test", "Introduction to Algorithms", 6, 7, 0, false, 0}, // jatuh tempo besok
	{"rina@perpus.test", "The Pragmatic Programmer", 35, 14, 0, true, 25},
	{"dimas@perpus.test", "A Brief History of Time", 18, 14, 0, true, 6},
}

func hash(pw string) string {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("gagal membuat hash kata sandi seed: %v", err)
	}
	return string(h)
}

// Jalankan membuat akun admin dan (bila SEED_DEMO aktif) data demo.
func Jalankan(db *gorm.DB, cfg *config.Config) {
	seedAdmin(db, cfg)
	if !cfg.SeedDemo {
		return
	}
	seedPengguna(db)
	seedKatalog(db)
}

func seedAdmin(db *gorm.DB, cfg *config.Config) {
	email := strings.ToLower(strings.TrimSpace(cfg.AdminEmail))
	pass := cfg.AdminPass
	if pass == "" && cfg.SeedDemo {
		pass = AdminPassDefault
	}
	if email == "" || pass == "" {
		return
	}
	var n int64
	db.Model(&model.User{}).Where("email = ?", email).Count(&n)
	if n > 0 {
		return
	}
	admin := model.User{Nama: cfg.AdminNama, Email: email, Password: hash(pass), Peran: model.PeranAdmin}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("gagal membuat admin: %v", err)
	}
	log.Printf("akun admin dibuat: %s", email)
}

func seedPengguna(db *gorm.DB) {
	pw := hash(UserPassDefault)
	for _, a := range penggunaDemo {
		var n int64
		db.Model(&model.User{}).Where("email = ?", a.Email).Count(&n)
		if n > 0 {
			continue
		}
		u := model.User{Nama: a.Nama, Email: a.Email, Password: pw, Peran: a.Peran}
		if err := db.Create(&u).Error; err != nil {
			log.Fatalf("gagal membuat akun demo %s: %v", a.Email, err)
		}
		log.Printf("akun demo dibuat: %s", a.Email)
	}
}

// seedKatalog hanya berjalan jika kategori, buku, dan peminjaman masih kosong,
// sehingga data yang sudah diubah/dihapus admin tidak dikembalikan lagi.
func seedKatalog(db *gorm.DB) {
	var nk, nb, np int64
	db.Model(&model.Kategori{}).Count(&nk)
	db.Model(&model.Buku{}).Count(&nb)
	db.Model(&model.Peminjaman{}).Count(&np)
	if nk+nb+np > 0 {
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		kat := map[string]uint{}
		for _, k := range kategoriDemo {
			row := model.Kategori{Nama: k.Nama, Deskripsi: k.Deskripsi}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			kat[k.Nama] = row.ID
		}

		buku := map[string]uint{}
		for _, b := range bukuDemo {
			row := model.Buku{Judul: b.Judul, Penulis: b.Penulis, Tahun: b.Tahun, Stok: b.Stok, KategoriID: kat[b.Kategori]}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			buku[b.Judul] = row.ID
		}

		var users []model.User
		if err := tx.Find(&users).Error; err != nil {
			return err
		}
		uid := map[string]uint{}
		for _, u := range users {
			uid[u.Email] = u.ID
		}

		now := time.Now()
		for _, p := range pinjamDemo {
			userID, ok1 := uid[p.Email]
			bukuID, ok2 := buku[p.Judul]
			if !ok1 || !ok2 {
				continue
			}
			pinjam := now.AddDate(0, 0, -p.HariLalu)
			row := model.Peminjaman{
				UserID: userID, BukuID: bukuID, TanggalPinjam: pinjam,
				JatuhTempo:   pinjam.AddDate(0, 0, p.Durasi+model.HariPerpanjangan*p.Perpanjang),
				Perpanjangan: p.Perpanjang,
				Status:       model.StatusDipinjam,
			}
			if p.Selesai {
				kembali := now.AddDate(0, 0, -p.KembaliLalu)
				row.TanggalKembali = &kembali
				row.Status = model.StatusDikembalikan
			} else {
				// pinjaman aktif mengurangi stok, sama seperti alur peminjaman biasa
				if err := tx.Model(&model.Buku{}).Where("id = ?", bukuID).
					UpdateColumn("stok", gorm.Expr("stok - 1")).Error; err != nil {
					return err
				}
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("seed katalog gagal (diabaikan): %v", err)
		return
	}
	log.Printf("data demo dibuat: %d kategori, %d buku, %d peminjaman", len(kategoriDemo), len(bukuDemo), len(pinjamDemo))
}
