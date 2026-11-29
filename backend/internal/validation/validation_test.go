package validation

import "testing"

type contoh struct {
	Email string `json:"email" validate:"required,email"`
	Umur  int    `json:"umur" validate:"gte=17,lte=60"`
}

func TestValid(t *testing.T) {
	if errs := Struct(&contoh{Email: "a@b.com", Umur: 20}); errs != nil {
		t.Fatalf("seharusnya valid, dapat %v", errs)
	}
}

func TestPesanPerKolomMemakaiNamaJSON(t *testing.T) {
	errs := Struct(&contoh{Email: "bukan-email", Umur: 5})
	if errs["email"] != "format email tidak valid" {
		t.Fatalf("pesan email salah: %v", errs)
	}
	if errs["umur"] != "minimal 17" {
		t.Fatalf("pesan umur salah: %v", errs)
	}
}
