package captcha

import (
	"bytes"
	"image/png"
	"testing"
)

func TestGenerateAndCheck(t *testing.T) {
	c := New()

	value, key, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if value == "" || key == "" {
		t.Fatal("empty value or key")
	}

	if !c.Check(value, key) {
		t.Fatal("correct code should pass")
	}
	if c.Check("wrong", key) {
		t.Fatal("wrong code should not pass")
	}
}

func TestCheckCaseInsensitive(t *testing.T) {
	c := New()
	c.CodeSet = "abc"

	value, key, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	upper := ""
	for _, r := range value {
		if r >= 'a' && r <= 'z' {
			r -= 32
		}
		upper += string(r)
	}

	if !c.Check(upper, key) {
		t.Fatal("check should be case-insensitive")
	}
}

func TestCreatePNG(t *testing.T) {
	c := New()

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	data, err := c.Create(value)
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid png: %v", err)
	}
	if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		t.Fatal("invalid image size")
	}
}

func TestCreateMath(t *testing.T) {
	c := New()
	c.Math = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create math error: %v", err)
	}
}

func TestCreateZh(t *testing.T) {
	c := New()
	c.UseZh = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create zh error: %v", err)
	}
}

func TestCreateAPI(t *testing.T) {
	c := New()

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	img, err := c.CreateAPI(value)
	if err != nil {
		t.Fatal(err)
	}
	if len(img) == 0 || img[:22] != "data:image/png;base64," {
		t.Fatal("invalid data uri")
	}
}

func TestCreateWithImgBg(t *testing.T) {
	c := New()
	c.UseImgBg = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create with background error: %v", err)
	}
}
