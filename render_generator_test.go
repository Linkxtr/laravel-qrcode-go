package qrcode_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/image/bmp"
	"golang.org/x/image/webp"

	_ "image/jpeg"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

func tinyPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 30, G: 64, B: 175, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestBuilderImmutabilityAndConcurrency(t *testing.T) {
	t.Parallel()

	base := qrcode.New()
	cfg := base.Config()
	if cfg.Size != 200 || cfg.Margin != 1 || cfg.Format != qrcode.FormatSVG || cfg.ErrorCorrection != qrcode.ErrorLow || cfg.Style != qrcode.StyleSquare {
		t.Fatalf("unexpected default config: %+v", cfg)
	}

	sized := base.Size(400).Margin(4).Format(qrcode.FormatPNG)
	if base.Config().Size != 200 || base.Config().Margin != 1 || base.Config().Format != qrcode.FormatSVG {
		t.Fatal("base generator mutated after chaining")
	}
	if sized.Config().Size != 400 || sized.Config().Margin != 4 || sized.Config().Format != qrcode.FormatPNG {
		t.Fatalf("unexpected sized config: %+v", sized.Config())
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			g := base.Size(120+idx*10).Style(qrcode.StyleDot, 0.7).Color(qrcode.NewRGB(uint8(idx*10), 20, 40))
			res, err := g.Generate("https://linkx.tr")
			if err != nil {
				t.Errorf("concurrent generate failed: %v", err)
				return
			}
			if !res.IsSVG() {
				t.Errorf("expected SVG result")
			}
		}(i)
	}
	wg.Wait()

	quick, err := qrcode.Quick("https://linkx.tr")
	if err != nil || !quick.IsSVG() || !strings.Contains(quick.String(), "<svg") {
		t.Fatalf("Quick failed: %v", err)
	}
}

func TestGeneratesAllSixFormats(t *testing.T) {
	t.Parallel()
	payload := "https://linkx.tr"

	svg, err := qrcode.WithSize(240).Generate(payload)
	if err != nil {
		t.Fatalf("SVG generate: %v", err)
	}
	if !svg.IsSVG() || !strings.HasPrefix(svg.String(), "<?xml") || !strings.Contains(svg.String(), `width="240" height="240"`) {
		t.Errorf("unexpected SVG output")
	}
	if !strings.HasPrefix(svg.ToHTML(), "<svg") || !strings.HasPrefix(string(svg.ToTemplateHTML()), "<svg") {
		t.Errorf("ToHTML should strip xml prolog")
	}
	if !strings.HasPrefix(svg.ToDataURI(), "data:image/svg+xml;base64,") {
		t.Errorf("unexpected SVG data URI: %s", svg.ToDataURI())
	}

	pngRes, err := qrcode.WithSize(180).Format(qrcode.FormatPNG).Generate(payload)
	if err != nil {
		t.Fatalf("PNG generate: %v", err)
	}
	if pngRes.IsSVG() || pngRes.String() != "" {
		t.Errorf("PNG should not report IsSVG or text String()")
	}
	if !bytes.HasPrefix(pngRes.Bytes(), []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Errorf("invalid PNG magic bytes")
	}
	decodedPNG, _, err := image.Decode(bytes.NewReader(pngRes.Bytes()))
	if err != nil || decodedPNG.Bounds().Dx() != 180 || decodedPNG.Bounds().Dy() != 180 {
		t.Fatalf("PNG decode failed: %v, bounds=%v", err, decodedPNG)
	}

	webpRes, err := qrcode.WithSize(160).Format(qrcode.FormatWEBP).Generate(payload)
	if err != nil {
		t.Fatalf("WebP generate: %v", err)
	}
	wb := webpRes.Bytes()
	if len(wb) < 12 || string(wb[:4]) != "RIFF" || string(wb[8:12]) != "WEBP" {
		t.Fatalf("invalid WebP RIFF header")
	}
	decodedWebP, err := webp.Decode(bytes.NewReader(wb))
	if err != nil || decodedWebP.Bounds().Dx() != 160 || decodedWebP.Bounds().Dy() != 160 {
		t.Fatalf("WebP decode failed: %v", err)
	}

	jpegRes, err := qrcode.WithSize(160).Format(qrcode.FormatJPEG).Generate(payload)
	if err != nil {
		t.Fatalf("JPEG generate: %v", err)
	}
	if !bytes.HasPrefix(jpegRes.Bytes(), []byte{0xFF, 0xD8, 0xFF}) {
		t.Fatalf("invalid JPEG magic bytes")
	}
	decodedJPEG, _, err := image.Decode(bytes.NewReader(jpegRes.Bytes()))
	if err != nil || decodedJPEG.Bounds().Dx() != 160 || decodedJPEG.Bounds().Dy() != 160 {
		t.Fatalf("JPEG decode failed: %v", err)
	}

	bmpRes, err := qrcode.WithSize(160).Format(qrcode.FormatBMP).Generate(payload)
	if err != nil {
		t.Fatalf("BMP generate: %v", err)
	}
	if !bytes.HasPrefix(bmpRes.Bytes(), []byte("BM")) {
		t.Fatalf("invalid BMP magic bytes")
	}
	decodedBMP, err := bmp.Decode(bytes.NewReader(bmpRes.Bytes()))
	if err != nil || decodedBMP.Bounds().Dx() != 160 || decodedBMP.Bounds().Dy() != 160 {
		t.Fatalf("BMP decode failed: %v", err)
	}

	epsRes, err := qrcode.WithSize(200).Format(qrcode.FormatEPS).Generate(payload)
	if err != nil {
		t.Fatalf("EPS generate: %v", err)
	}
	epsStr := epsRes.String()
	if !strings.HasPrefix(epsStr, "%!PS-Adobe-3.0 EPSF-3.0") ||
		!strings.Contains(epsStr, "%%BoundingBox: 0 0 200 200") ||
		!strings.Contains(epsStr, "setrgbcolor") ||
		!strings.Contains(epsStr, "showpage") {
		t.Errorf("unexpected EPS output")
	}
}

func TestStylesEyesColorsAndGradients(t *testing.T) {
	t.Parallel()

	svgRes, err := qrcode.WithSize(300).
		Style(qrcode.StyleDot, 0.8).
		Eye(qrcode.EyeCircle).
		InternalEye(qrcode.EyeRounded).
		EyeColor(0, qrcode.NewRGB(239, 68, 68), qrcode.NewRGB(153, 27, 27)).
		EyeColor(1, qrcode.NewRGB(16, 185, 129)).
		EyeColor(2, qrcode.NewRGB(59, 130, 246), qrcode.NewRGB(30, 64, 175)).
		Generate("https://linkx.tr")
	if err != nil {
		t.Fatalf("styled SVG error: %v", err)
	}
	s := svgRes.String()
	for _, substr := range []string{"<circle", "#ef4444", "#991b1b", "#10b981", "#3b82f6", "#1e40af"} {
		if !strings.Contains(s, substr) {
			t.Errorf("SVG missing %q", substr)
		}
	}

	// Verify raster rendering with Dot, Round, eyes, eye colors, and all 5 gradients.
	for _, st := range []qrcode.Style{qrcode.StyleSquare, qrcode.StyleDot, qrcode.StyleRound} {
		for _, gt := range []qrcode.GradientType{
			qrcode.GradientVertical,
			qrcode.GradientHorizontal,
			qrcode.GradientDiagonal,
			qrcode.GradientInverseDiagonal,
			qrcode.GradientRadial,
		} {
			res, err := qrcode.WithSize(140).
				Format(qrcode.FormatPNG).
				Style(st, 0.7).
				Eye(qrcode.EyeRounded).
				InternalEye(qrcode.EyeCircle).
				EyeColor(0, qrcode.NewRGB(200, 30, 30)).
				Gradient(qrcode.NewRGB(99, 102, 241), qrcode.NewRGB(236, 72, 153), gt).
				Generate("gradient-test")
			if err != nil {
				t.Fatalf("raster render (%v, %v) failed: %v", st, gt, err)
			}
			img, _, err := image.Decode(bytes.NewReader(res.Bytes()))
			if err != nil || img.Bounds().Dx() != 140 {
				t.Fatalf("decode failed for (%v, %v): %v", st, gt, err)
			}
		}
	}

	cmykColor, _ := qrcode.NewCMYK(100, 0, 0, 0)
	cmykEPS, err := qrcode.New().Format(qrcode.FormatEPS).CMYK().Color(cmykColor).Generate("cmyk")
	if err != nil || !strings.Contains(cmykEPS.String(), "setcmykcolor") {
		t.Fatalf("CMYK EPS failed: %v", err)
	}

	grayEPS, err := qrcode.New().Format(qrcode.FormatEPS).Gray(20, 95).Generate("gray")
	if err != nil || !strings.Contains(grayEPS.String(), "setgray") {
		t.Fatalf("Gray EPS failed: %v", err)
	}
}

func TestLogoMergeAndValidation(t *testing.T) {
	t.Parallel()
	logo := tinyPNGBytes(t)

	for _, fmtType := range []qrcode.Format{
		qrcode.FormatSVG,
		qrcode.FormatPNG,
		qrcode.FormatWEBP,
		qrcode.FormatJPEG,
		qrcode.FormatBMP,
		qrcode.FormatEPS,
	} {
		res, err := qrcode.WithSize(200).
			Format(fmtType).
			ErrorCorrection(qrcode.ErrorHigh).
			MergeBytes(logo, 0.25).
			Generate("https://linkx.tr")
		if err != nil {
			t.Fatalf("merge in format %v failed: %v", fmtType, err)
		}
		if fmtType == qrcode.FormatSVG && !strings.Contains(res.String(), `href="data:image/png;base64,`) {
			t.Errorf("SVG merge missing embedded image")
		}
		if fmtType == qrcode.FormatEPS && !strings.Contains(res.String(), "colorimage") {
			t.Errorf("EPS merge missing colorimage")
		}
	}

	// Merge from disk
	tmpDir := t.TempDir()
	logoPath := filepath.Join(tmpDir, "logo.png")
	if err := os.WriteFile(logoPath, logo, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := qrcode.New().Merge(logoPath, 0.2).Generate("disk-logo"); err != nil {
		t.Fatalf("Merge from disk failed: %v", err)
	}

	// Validation errors
	if _, err := qrcode.New().MergeBytes(logo, 0.005).Generate("x"); err == nil {
		t.Error("expected merge pct < 0.01 error")
	}
	if _, err := qrcode.New().MergeBytes(logo, 0.51).Generate("x"); err == nil {
		t.Error("expected merge pct > 0.50 error")
	}
	if _, err := qrcode.New().MergeBytes([]byte("<svg></svg>"), 0.2).Generate("x"); err == nil {
		t.Error("expected invalid image bytes error")
	}
	if _, err := qrcode.New().Merge(filepath.Join(tmpDir, "missing.png"), 0.2).Generate("x"); err == nil {
		t.Error("expected missing merge file error")
	}
	if _, err := qrcode.WithSize(0).Generate("a"); err == nil {
		t.Error("expected invalid size error")
	}
	if _, err := qrcode.New().Margin(-1).Generate("a"); err == nil {
		t.Error("expected invalid margin error")
	}
	if _, err := qrcode.New().Style(qrcode.StyleDot, 1.5).Generate("a"); err == nil {
		t.Error("expected invalid style size error")
	}
	if _, err := qrcode.New().EyeColor(3, qrcode.NewRGB(0, 0, 0)).Generate("a"); err == nil {
		t.Error("expected invalid eye number error")
	}
	if _, err := qrcode.New().Gray(101).Generate("a"); err == nil {
		t.Error("expected invalid gray error")
	}
}

func TestResultHTTPAndFileSaving(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "qr.svg")
	res, err := qrcode.New().GenerateToFile("hello", outPath)
	if err != nil {
		t.Fatalf("GenerateToFile failed: %v", err)
	}
	diskBytes, err := os.ReadFile(outPath)
	if err != nil || !bytes.Equal(diskBytes, res.Bytes()) {
		t.Fatalf("saved file mismatch: %v", err)
	}
	if err := res.SaveToFile(filepath.Join(tmpDir, "nonexistent", "qr.svg")); err == nil {
		t.Error("expected error saving to missing directory")
	}

	req := httptest.NewRequest(http.MethodGet, "/qr", nil)
	rec := httptest.NewRecorder()
	res.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ServeHTTP status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "image/svg+xml" {
		t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Cache-Control") != "private, max-age=86400" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	etag := rec.Header().Get("ETag")
	if !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Errorf("unexpected ETag: %q", etag)
	}

	req304 := httptest.NewRequest(http.MethodGet, "/qr", nil)
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	res.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match status = %d, want 304", rec304.Code)
	}
	if rec304.Body.Len() != 0 {
		t.Errorf("304 response should have empty body, got %d bytes", rec304.Body.Len())
	}
}

func TestCacheAndConvenienceDataTypes(t *testing.T) {
	t.Parallel()

	c := qrcode.NewCache()
	cfg := qrcode.DefaultConfig()
	cfg.CacheEnabled = true
	ttl := 60 * time.Second
	cfg.CacheTTL = &ttl

	first, err := c.GetOrRender(cfg, "cache-payload")
	if err != nil || c.Len() != 1 {
		t.Fatalf("GetOrRender failed: %v, len=%d", err, c.Len())
	}
	second, err := c.GetOrRender(cfg, "cache-payload")
	if err != nil || !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatalf("cache hit mismatch: %v", err)
	}

	shortTTL := 15 * time.Millisecond
	cfg.CacheTTL = &shortTTL
	if _, err := c.GetOrRender(cfg, "expire-me"); err != nil {
		t.Fatal(err)
	}
	key := c.CacheKey(cfg, "expire-me")
	time.Sleep(35 * time.Millisecond)
	if _, ok := c.Get(key); ok {
		t.Error("expected cache entry to expire")
	}

	// Concurrent cache usage
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := qrcode.New().Cache(time.Minute).Generate("shared-cache-key")
			if err != nil {
				t.Errorf("concurrent cached generate error: %v", err)
			}
		}()
	}
	wg.Wait()

	gen := qrcode.WithSize(150)
	checks := []struct {
		name string
		fn   func() (*qrcode.Result, error)
	}{
		{"WiFi", func() (*qrcode.Result, error) { return gen.WiFi(qrcode.NewWiFi("Office")) }},
		{"Email", func() (*qrcode.Result, error) { return gen.Email(qrcode.NewEmail("hi@linkx.tr")) }},
		{"PhoneNumber", func() (*qrcode.Result, error) { return gen.PhoneNumber(qrcode.NewPhoneNumber("+15551234567")) }},
		{"SMS", func() (*qrcode.Result, error) { return gen.SMS(qrcode.NewSMS("+15551234567")) }},
		{"WhatsApp", func() (*qrcode.Result, error) { return gen.WhatsApp(qrcode.NewWhatsApp("+15551234567")) }},
		{"Telegram", func() (*qrcode.Result, error) { return gen.Telegram(qrcode.NewTelegram("linkxtr")) }},
		{"Geo", func() (*qrcode.Result, error) { return gen.Geo(qrcode.NewGeo(30.0444, 31.2357)) }},
		{"BTC", func() (*qrcode.Result, error) {
			return gen.BTC(qrcode.NewBTC("1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", 0.5))
		}},
		{"Ethereum", func() (*qrcode.Result, error) {
			return gen.Ethereum(qrcode.NewEthereum("0x71C7656EC7ab88b098defB751B7401B5f6d8976F"))
		}},
		{"MeCard", func() (*qrcode.Result, error) { return gen.MeCard(qrcode.NewMeCard("Khaled")) }},
		{"VCard", func() (*qrcode.Result, error) { return gen.VCard(qrcode.NewVCard("Khaled")) }},
		{"CalendarEvent", func() (*qrcode.Result, error) {
			return gen.CalendarEvent(qrcode.NewCalendarEvent("Launch", int64(100), int64(200)))
		}},
		{"DataTypeFunc", func() (*qrcode.Result, error) {
			return gen.GenerateData(qrcode.DataTypeFunc(func() (string, error) { return "custom", nil }))
		}},
	}
	for _, tc := range checks {
		res, err := tc.fn()
		if err != nil || !res.IsSVG() {
			t.Errorf("%s convenience method failed: %v", tc.name, err)
		}
	}
}
