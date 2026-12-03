package laravelqr_test

import (
	"bytes"
	"html/template"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
	"github.com/Linkxtr/laravel-qrcode-go/laravelqr"
)

func testPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 15, G: 118, B: 110, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLoadConfigFromEnvAndNewFromEnv(t *testing.T) {
	t.Parallel()

	env := config.NewEnv(map[string]string{
		"QRCODE_FORMAT":           "png",
		"QRCODE_SIZE":             "320",
		"QRCODE_MARGIN":           "3",
		"QRCODE_ERROR_CORRECTION": "H",
		"QRCODE_CACHE_ENABLED":    "true",
		"QRCODE_CACHE_TTL":        "1200",
		"QRCODE_CACHE_STORE":      "memory",
	})

	cfg, err := laravelqr.LoadConfigFromEnv(env)
	if err != nil {
		t.Fatalf("LoadConfigFromEnv failed: %v", err)
	}
	if cfg.Format != qrcode.FormatPNG || cfg.Size != 320 || cfg.Margin != 3 ||
		cfg.ErrorCorrection != qrcode.ErrorHigh || !cfg.CacheEnabled ||
		cfg.CacheTTL == nil || *cfg.CacheTTL != 1200*time.Second || cfg.CacheStore != "memory" {
		t.Fatalf("unexpected env config: %+v", cfg)
	}

	gen, err := laravelqr.NewFromEnv(env)
	if err != nil {
		t.Fatalf("NewFromEnv failed: %v", err)
	}
	if gen.Config().Size != 320 || gen.Config().Format != qrcode.FormatPNG {
		t.Fatalf("unexpected generator config: %+v", gen.Config())
	}

	badEnv := config.NewEnv(map[string]string{"QRCODE_SIZE": "0"})
	if _, err := laravelqr.LoadConfigFromEnv(badEnv); err == nil {
		t.Error("expected error for QRCODE_SIZE=0")
	}
}

func TestGenerateCachedWithLaravelCache(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelqr.Package()},
	}, laraveltest.Env(map[string]string{
		"CACHE_STORE": "memory",
	}))
	ctx := client.Context()

	gen := qrcode.New().Size(160).Cache(10 * time.Minute)
	key := gen.CacheKey("cached-payload")

	res1, err := laravelqr.GenerateCached(ctx, gen, "cached-payload")
	if err != nil {
		t.Fatalf("GenerateCached failed: %v", err)
	}
	has, err := cache.Has(ctx, key)
	if err != nil || !has {
		t.Fatalf("expected Laravel cache to contain key %q (has=%v, err=%v)", key, has, err)
	}

	res2, err := laravelqr.GenerateDataCached(ctx, gen, qrcode.DataTypeFunc(func() (string, error) {
		return "cached-payload", nil
	}))
	if err != nil || !bytes.Equal(res1.Bytes(), res2.Bytes()) {
		t.Fatalf("GenerateDataCached mismatch: %v", err)
	}

	// Named store
	namedGen := gen.CacheStore("memory")
	if _, err := laravelqr.GenerateCached(ctx, namedGen, "named-store-payload"); err != nil {
		t.Fatalf("GenerateCached named store failed: %v", err)
	}

	// Disabled cache bypasses Laravel cache
	uncachedGen := qrcode.New().WithoutCache()
	if _, err := laravelqr.GenerateCached(ctx, uncachedGen, "bypassed"); err != nil {
		t.Fatalf("GenerateCached uncached failed: %v", err)
	}
	if has, _ := cache.Has(ctx, uncachedGen.CacheKey("bypassed")); has {
		t.Error("expected disabled cache not to store entry")
	}
}

func TestConsoleCommandQRCodeGenerate(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelqr.Package()},
	})

	client.Command("qrcode:generate https://linkx.tr --size 180 --style dot --eye circle --color '#1e40af' --bg '#ffffff'").
		AssertSuccessful().
		AssertOutputContains("<svg")

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "cli.png")
	client.CommandArgs([]string{
		"qrcode:generate", "https://linkx.tr",
		"--output", outPath,
		"--format", "png",
		"--size", "180",
		"--margin", "2",
		"--error-correction", "H",
	}).AssertSuccessful().AssertErrorOutputContains("QR code saved to")

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", outPath, err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 180 || img.Bounds().Dy() != 180 {
		t.Fatalf("unexpected CLI PNG output: %v", err)
	}

	// Gradient & merge flags
	client.Command("qrcode:generate https://linkx.tr --gradient-start '#0f5c54' --gradient-end '#38bdf8' --gradient-type diagonal").
		AssertSuccessful().
		AssertOutputContains("<linearGradient")

	logoPath := filepath.Join(tmpDir, "logo.png")
	if err := os.WriteFile(logoPath, testPNGBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	mergedOut := filepath.Join(tmpDir, "merged.png")
	client.CommandArgs([]string{
		"qrcode:generate", "https://linkx.tr",
		"--format", "png",
		"--size", "200",
		"--error-correction", "H",
		"--merge", logoPath,
		"--merge-percentage", "0.25",
		"--output", mergedOut,
	}).AssertSuccessful()

	// Partial flag validation errors
	client.Command("qrcode:generate https://linkx.tr --gradient-start '#000000'").AssertFailed()
	client.Command("qrcode:generate https://linkx.tr --gradient-type radial").AssertFailed()
	client.Command("qrcode:generate https://linkx.tr --merge-percentage 0.25").AssertFailed()
}

func TestTemplateFuncsAndHTTPHandler(t *testing.T) {
	t.Parallel()

	gen := qrcode.New().Size(180)
	tpl, err := template.New("test").Funcs(laravelqr.TemplateFuncs(gen)).Parse(
		`<div>{{qrcode .URL "style" "dot" "color" "#1e40af"}}</div><div>{{qrcode .URL}}</div>`,
	)
	if err != nil {
		t.Fatalf("template parse failed: %v", err)
	}
	var rendered bytes.Buffer
	if err := tpl.Execute(&rendered, map[string]string{"URL": "https://linkx.tr"}); err != nil {
		t.Fatalf("template execute failed: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, "<svg") || !strings.Contains(html, "#1e40af") {
		t.Errorf("unexpected rendered HTML:\n%s", html)
	}

	// Test HTTP Handler + 304 Not Modified via laraveltest
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelqr.Package()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/qr", laravelqr.Handler(gen, func(_ *web.Request) (string, error) {
					return "https://linkx.tr", nil
				}))
				route.Get("/qr.png", laravelqr.Handler(gen.Format(qrcode.FormatPNG), func(_ *web.Request) (string, error) {
					return "https://linkx.tr", nil
				}))
			},
		},
	})

	if laravelqr.From(client.Context()) == nil {
		t.Fatal("expected laravelqr.From(ctx) to return registered generator")
	}

	svgResp := client.Get("/qr").AssertOK().AssertSee("<svg")
	if svgResp.Header.Get("Content-Type") != "image/svg+xml" {
		t.Errorf("Content-Type = %q", svgResp.Header.Get("Content-Type"))
	}
	etag := svgResp.Header.Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag header")
	}

	client.WithHeader("If-None-Match", etag).Get("/qr").AssertStatus(http.StatusNotModified)

	pngResp := client.Get("/qr.png").AssertOK()
	if pngResp.Header.Get("Content-Type") != "image/png" {
		t.Errorf("PNG Content-Type = %q", pngResp.Header.Get("Content-Type"))
	}
}
