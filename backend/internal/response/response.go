package response

import "github.com/gofiber/fiber/v3"

// Body adalah format respons yang konsisten untuk seluruh API.
type Body struct {
	Sukses bool              `json:"sukses"`
	Pesan  string            `json:"pesan,omitempty"`
	Data   any               `json:"data,omitempty"`
	Meta   any               `json:"meta,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

type Meta struct {
	Halaman      int   `json:"halaman"`
	Batas        int   `json:"batas"`
	Total        int64 `json:"total"`
	TotalHalaman int   `json:"total_halaman"`
}

func OK(c fiber.Ctx, pesan string, data any) error {
	return c.Status(fiber.StatusOK).JSON(Body{Sukses: true, Pesan: pesan, Data: data})
}

func Created(c fiber.Ctx, pesan string, data any) error {
	return c.Status(fiber.StatusCreated).JSON(Body{Sukses: true, Pesan: pesan, Data: data})
}

func List(c fiber.Ctx, data any, meta Meta) error {
	return c.Status(fiber.StatusOK).JSON(Body{Sukses: true, Data: data, Meta: meta})
}

func Error(c fiber.Ctx, code int, pesan string) error {
	return c.Status(code).JSON(Body{Sukses: false, Pesan: pesan})
}

func Validation(c fiber.Ctx, errs map[string]string) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(Body{
		Sukses: false, Pesan: "Data tidak valid", Errors: errs,
	})
}
