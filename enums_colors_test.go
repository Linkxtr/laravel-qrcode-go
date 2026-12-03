package qrcode_test

import (
	"testing"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

func TestEnumsParseAndString(t *testing.T) {
	t.Parallel()

	formatCases := []struct {
		input string
		want  qrcode.Format
		mime  string
	}{
		{"svg", qrcode.FormatSVG, "image/svg+xml"},
		{" SVG ", qrcode.FormatSVG, "image/svg+xml"},
		{"png", qrcode.FormatPNG, "image/png"},
		{"eps", qrcode.FormatEPS, "application/postscript"},
		{"webp", qrcode.FormatWEBP, "image/webp"},
		{"jpeg", qrcode.FormatJPEG, "image/jpeg"},
		{"jpg", qrcode.FormatJPEG, "image/jpeg"},
		{"bmp", qrcode.FormatBMP, "image/bmp"},
	}
	for _, tc := range formatCases {
		got, err := qrcode.ParseFormat(tc.input)
		if err != nil {
			t.Fatalf("ParseFormat(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseFormat(%q) = %v, want %v", tc.input, got, tc.want)
		}
		if got.MimeType() != tc.mime {
			t.Errorf("%v.MimeType() = %q, want %q", got, got.MimeType(), tc.mime)
		}
	}
	if _, err := qrcode.ParseFormat("tiff"); err == nil {
		t.Error("ParseFormat(\"tiff\") expected error, got nil")
	}

	ecCases := []struct {
		input string
		want  qrcode.ErrorCorrectionLevel
		str   string
	}{
		{"l", qrcode.ErrorLow, "L"},
		{"low", qrcode.ErrorLow, "L"},
		{"M", qrcode.ErrorMedium, "M"},
		{"medium", qrcode.ErrorMedium, "M"},
		{"q", qrcode.ErrorQuartile, "Q"},
		{"quartile", qrcode.ErrorQuartile, "Q"},
		{"H", qrcode.ErrorHigh, "H"},
		{"high", qrcode.ErrorHigh, "H"},
	}
	for _, tc := range ecCases {
		got, err := qrcode.ParseErrorCorrectionLevel(tc.input)
		if err != nil {
			t.Fatalf("ParseErrorCorrectionLevel(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want || got.String() != tc.str {
			t.Errorf("ParseErrorCorrectionLevel(%q) = %v (%q), want %v (%q)", tc.input, got, got.String(), tc.want, tc.str)
		}
	}
	if _, err := qrcode.ParseErrorCorrectionLevel("X"); err == nil {
		t.Error("ParseErrorCorrectionLevel(\"X\") expected error, got nil")
	}

	if s, err := qrcode.ParseStyle("dot"); err != nil || s != qrcode.StyleDot || s.String() != "dot" {
		t.Errorf("ParseStyle(\"dot\") = %v, %v", s, err)
	}
	if _, err := qrcode.ParseStyle("zigzag"); err == nil {
		t.Error("ParseStyle(\"zigzag\") expected error, got nil")
	}

	if e, err := qrcode.ParseEyeStyle("pointy"); err != nil || e != qrcode.EyeRounded || e.String() != "rounded" {
		t.Errorf("ParseEyeStyle(\"pointy\") = %v, %v", e, err)
	}
	if e, err := qrcode.ParseEyeStyle("circle"); err != nil || e != qrcode.EyeCircle {
		t.Errorf("ParseEyeStyle(\"circle\") = %v, %v", e, err)
	}
	if _, err := qrcode.ParseEyeStyle("star"); err == nil {
		t.Error("ParseEyeStyle(\"star\") expected error, got nil")
	}

	if g, err := qrcode.ParseGradientType("inverse-diagonal"); err != nil || g != qrcode.GradientInverseDiagonal || g.String() != "inverse_diagonal" {
		t.Errorf("ParseGradientType(\"inverse-diagonal\") = %v, %v", g, err)
	}
	if _, err := qrcode.ParseGradientType("spiral"); err == nil {
		t.Error("ParseGradientType(\"spiral\") expected error, got nil")
	}

	if cm, err := qrcode.ParseColorModel("greyscale"); err != nil || cm != qrcode.ColorModelGray || cm.String() != "gray" {
		t.Errorf("ParseColorModel(\"greyscale\") = %v, %v", cm, err)
	}
	if _, err := qrcode.ParseColorModel("hsl"); err == nil {
		t.Error("ParseColorModel(\"hsl\") expected error, got nil")
	}
}

func TestColorsParsingAndConversion(t *testing.T) {
	t.Parallel()

	c3, err := qrcode.ParseHex("#f50")
	if err != nil {
		t.Fatalf("ParseHex(#f50) error: %v", err)
	}
	if c3 != qrcode.NewRGB(255, 85, 0) {
		t.Errorf("ParseHex(#f50) = %+v, want {255 85 0 100}", c3)
	}
	if c3.ToHex() != "#ff5500" {
		t.Errorf("ToHex() = %q, want #ff5500", c3.ToHex())
	}
	if c3.ToCSS() != "rgb(255, 85, 0)" {
		t.Errorf("ToCSS() = %q, want rgb(255, 85, 0)", c3.ToCSS())
	}

	c6, err := qrcode.ParseHex("ff5600")
	if err != nil || c6 != qrcode.NewRGB(255, 86, 0) {
		t.Errorf("ParseHex(ff5600) = %+v, %v", c6, err)
	}

	c8, err := qrcode.ParseHex("#ff560080")
	if err != nil {
		t.Fatalf("ParseHex(#ff560080) error: %v", err)
	}
	if c8.R != 255 || c8.G != 86 || c8.B != 0 || c8.A != 50 {
		t.Errorf("ParseHex(#ff560080) = %+v, want A=50", c8)
	}
	if c8.ToCSS() != "rgba(255, 86, 0, 0.50)" {
		t.Errorf("c8.ToCSS() = %q, want rgba(255, 86, 0, 0.50)", c8.ToCSS())
	}

	csv, err := qrcode.ParseRGB("10, 20, 30, 50")
	if err != nil || csv.R != 10 || csv.G != 20 || csv.B != 30 || csv.A != 50 {
		t.Errorf("ParseRGB CSV = %+v, %v", csv, err)
	}
	if _, err := qrcode.ParseRGB("10,20,30,101"); err == nil {
		t.Error("ParseRGB alpha 101 should fail")
	}
	if _, err := qrcode.ParseHex("#12345"); err == nil {
		t.Error("ParseHex 5-char should fail")
	}

	cmyk, err := qrcode.NewCMYK(100, 0, 0, 0)
	if err != nil {
		t.Fatalf("NewCMYK error: %v", err)
	}
	if rgb := cmyk.ToRGB(); rgb != qrcode.NewRGB(0, 255, 255) {
		t.Errorf("CMYK(100,0,0,0).ToRGB() = %+v, want cyan", rgb)
	}
	if _, err := qrcode.NewCMYK(101, 0, 0, 0); err == nil {
		t.Error("NewCMYK(101,...) should fail")
	}

	gray, err := qrcode.NewGray(0)
	if err != nil {
		t.Fatalf("NewGray(0) error: %v", err)
	}
	if rgb := gray.ToRGB(); rgb != qrcode.NewRGB(0, 0, 0) {
		t.Errorf("Gray(0).ToRGB() = %+v, want black", rgb)
	}
	if _, err := qrcode.NewGray(101); err == nil {
		t.Error("NewGray(101) should fail")
	}
}
