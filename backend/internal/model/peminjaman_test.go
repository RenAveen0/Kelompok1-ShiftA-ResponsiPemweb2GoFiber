package model

import (
	"testing"
	"time"
)

func TestHitungTepatWaktu(t *testing.T) {
	now := time.Now()
	p := Peminjaman{JatuhTempo: now.Add(48 * time.Hour), Status: StatusDipinjam}
	p.Hitung(now)
	if p.Terlambat || p.Denda != 0 {
		t.Fatalf("seharusnya tidak terlambat, dapat %+v", p)
	}
}

func TestHitungTerlambatDibulatkanKeAtas(t *testing.T) {
	now := time.Now()
	// terlambat 2 hari 1 jam -> 3 hari
	p := Peminjaman{JatuhTempo: now.Add(-49 * time.Hour), Status: StatusDipinjam}
	p.Hitung(now)
	if !p.Terlambat || p.HariTerlambat != 3 || p.Denda != 3*DendaPerHari {
		t.Fatalf("hasil tidak sesuai: %+v", p)
	}
}

func TestHitungPakaiTanggalKembali(t *testing.T) {
	now := time.Now()
	kembali := now.Add(-24 * time.Hour)
	p := Peminjaman{JatuhTempo: now.Add(-48 * time.Hour), TanggalKembali: &kembali, Status: StatusDikembalikan}
	p.Hitung(now)
	if p.HariTerlambat != 1 || p.Denda != DendaPerHari {
		t.Fatalf("denda harus dihitung sampai tanggal kembali: %+v", p)
	}
}
