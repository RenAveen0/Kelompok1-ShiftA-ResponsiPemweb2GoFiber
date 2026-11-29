package handler

import (
	"testing"

	"perpustakaan-mini/internal/validation"
)

func TestBuatPenggunaPeranHarusValid(t *testing.T) {
	ok := BuatPenggunaRequest{Nama: "Budi", Email: "budi@x.com", Password: "rahasia1", Peran: "admin"}
	if errs := validation.Struct(&ok); errs != nil {
		t.Fatalf("seharusnya valid: %v", errs)
	}
	bad := ok
	bad.Peran = "superadmin"
	if errs := validation.Struct(&bad); errs["peran"] == "" {
		t.Fatalf("peran tak dikenal harus ditolak: %v", errs)
	}
}

func TestUbahPenggunaPasswordOpsional(t *testing.T) {
	req := UbahPenggunaRequest{Nama: "Budi", Email: "budi@x.com", Peran: "member"}
	if errs := validation.Struct(&req); errs != nil {
		t.Fatalf("password kosong harus diizinkan: %v", errs)
	}
	req.Password = "123"
	if errs := validation.Struct(&req); errs["password"] == "" {
		t.Fatalf("password pendek harus ditolak: %v", errs)
	}
}
