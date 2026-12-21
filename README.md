# laravel-qrcode-go

[![Go Reference](https://pkg.go.dev/badge/github.com/Linkxtr/laravel-qrcode-go.svg)](https://pkg.go.dev/github.com/Linkxtr/laravel-qrcode-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/Linkxtr/laravel-qrcode-go)](https://goreportcard.com/report/github.com/Linkxtr/laravel-qrcode-go)
[![GitHub Release](https://img.shields.io/github/v/release/Linkxtr/laravel-qrcode-go)](https://github.com/Linkxtr/laravel-qrcode-go/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Linkxtr/laravel-qrcode-go/1.x)](go.mod)
[![License](https://img.shields.io/github/license/Linkxtr/laravel-qrcode-go)](LICENSE)
[![CI](https://github.com/Linkxtr/laravel-qrcode-go/actions/workflows/ci.yml/badge.svg?branch=1.x)](https://github.com/Linkxtr/laravel-qrcode-go/actions/workflows/ci.yml)

A clean, modern, pure-Go QR code generator for **Go** and **Laravel for Go** (`go.laravel.com`), engineered with full feature parity to [`linkxtr/laravel-qrcode`](https://github.com/Linkxtr/laravel-qrcode).

- **100% Pure Go (`CGO_ENABLED=0`)**: Zero CGo, zero Imagick/GD/libwebp system dependencies (even WebP encoding/decoding is pure Go!).
- **Immutable Fluent Builder (`*qrcode.Generator`)**: Every setter clones configuration — safe to share across goroutines and HTTP handlers.
- **6 Output Formats**: `SVG`, `PNG`, `EPS`, `WebP`, `JPEG`, `BMP`.
- **Rich Styling**: Module shapes (`Square`, `Dot`, `Round`), corner finder eyes (`Square`, `Circle`, `Rounded`), separate `InternalEye`, per-eye `EyeColor`, and 5 gradients (`Vertical`, `Horizontal`, `Diagonal`, `InverseDiagonal`, `Radial`).
- **Color Models**: `RGB`, `CMYK`, and `Gray` (with native PostScript color operators in EPS).
- **Centered Logo Overlay**: `Merge` / `MergeBytes` for PNG, JPEG, GIF, BMP, and WebP logos (`0.01..0.50` scale).
- **12 Structured DataTypes + Custom Support**: `WiFi`, `VCard`, `MeCard`, `Email`, `SMS`, `PhoneNumber`, `WhatsApp`, `Telegram`, `Geo`, `BTC`, `Ethereum`, `CalendarEvent`, plus `DataType` interface & `DataTypeFunc`.
- **Thread-Safe Caching & HTTP Serving**: In-memory TTL cache (`Cache(ttl)`) and `Result.ServeHTTP` with `Content-Type`, `ETag`, `Cache-Control`, and `304 Not Modified`.
- **First-Class `go.laravel.com` Integration (`laravelqr`)**: Env loader (`QRCODE_*`), `go.laravel.com/cache` backend, `qrcode:generate` console command, `html/template` `qrcode(...)` helper, `web.Handler`, and `laravel.Package`.

---

## Installation

```bash
go get github.com/Linkxtr/laravel-qrcode-go@v1.0.0
```

---

## Quick Start (Standalone Pure Go)

```go
package main

import (
	"log"
	"time"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

func main() {
	// Quick SVG generation
	svg, err := qrcode.Quick("https://linkx.tr")
	if err != nil {
		log.Fatal(err)
	}
	_ = svg.SaveToFile("qr.svg")

	// Fluent styled PNG with gradient & logo merge
	fg, _ := qrcode.ParseHex("#1e40af")
	end, _ := qrcode.ParseHex("#38bdf8")

	res, err := qrcode.New().
		Size(400).
		Margin(2).
		Format(qrcode.FormatPNG).
		ErrorCorrection(qrcode.ErrorHigh).
		Style(qrcode.StyleDot, 0.8).
		Eye(qrcode.EyeRounded).
		InternalEye(qrcode.EyeCircle).
		Gradient(fg, end, qrcode.GradientDiagonal).
		Merge("logo.png", 0.25).
		Cache(10 * time.Minute).
		Generate("https://linkx.tr")
	if err != nil {
		log.Fatal(err)
	}
	_ = res.SaveToFile("styled.png")
}
```

### Structured DataTypes

```go
gen := qrcode.WithSize(300)

_, _ = gen.WiFi(qrcode.NewWiFi("OfficeNet").Encryption("WPA2").Password("secret"))
_, _ = gen.VCard(qrcode.NewVCard("Khaled Sadek").Company("Linkxtr").EmailWork("hi@linkx.tr"))
_, _ = gen.MeCard(qrcode.NewMeCard("Khaled").Phone("+201000000000").URL("https://linkx.tr"))
_, _ = gen.Email(qrcode.NewEmail("hi@linkx.tr").Subject("Hello"))
_, _ = gen.SMS(qrcode.NewSMS("+15551234567").Message("Hi!"))
_, _ = gen.PhoneNumber(qrcode.NewPhoneNumber("+15551234567"))
_, _ = gen.WhatsApp(qrcode.NewWhatsApp("+15551234567").Message("Hey"))
_, _ = gen.Telegram(qrcode.NewTelegram("@linkxtr"))
_, _ = gen.Geo(qrcode.NewGeo(30.0444, 31.2357).Name("Cairo"))
_, _ = gen.BTC(qrcode.NewBTC("1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", "0.01"))
_, _ = gen.Ethereum(qrcode.NewEthereumWithAmount("0x71C7656EC7ab88b098defB751B7401B5f6d8976F", 0.5))
_, _ = gen.CalendarEvent(qrcode.NewCalendarEvent("Launch", "2026-05-01T10:00:00Z", "2026-05-01T11:00:00Z"))

// Custom DataType
_, _ = gen.GenerateData(qrcode.DataTypeFunc(func() (string, error) {
	return "custom://payload", nil
}))
```

---

## Laravel for Go Integration (`laravelqr`)

```go
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
	"github.com/Linkxtr/laravel-qrcode-go/laravelqr"
)

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{laravelqr.Package()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/qr", laravelqr.Handler(qrcode.New().Size(280), func(r *web.Request) (string, error) {
					return "https://linkx.tr", nil
				}))
			},
		},
	})
}
```

### Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `QRCODE_FORMAT` | `svg` | Output format (`svg`, `png`, `eps`, `webp`, `jpeg`, `bmp`) |
| `QRCODE_SIZE` | `200` | Output pixel width and height |
| `QRCODE_MARGIN` | `1` | Quiet-zone margin in modules |
| `QRCODE_ERROR_CORRECTION` | `L` | Error correction level (`L`, `M`, `Q`, `H`) |
| `QRCODE_CACHE_ENABLED` | `false` | Enable Laravel cache backend for `GenerateCached` |
| `QRCODE_CACHE_TTL` | `3600` | Cache TTL in seconds or Go duration |
| `QRCODE_CACHE_STORE` | `""` | Named Laravel cache store (defaults to default store) |

### Console Command (`qrcode:generate`)

```bash
go run . qrcode:generate "https://linkx.tr" \
  --format png --size 320 --margin 2 --error-correction H \
  --style dot --eye rounded --color "#1e40af" --bg "#ffffff" \
  --gradient-start "#0f5c54" --gradient-end "#38bdf8" --gradient-type diagonal \
  --merge logo.png --merge-percentage 0.25 --output qr.png
```

### Template Helper

`laravelqr.TemplateFuncs(gen)` (automatically registered by `laravelqr.Package()`) exposes `qrcode`:

```html
{{ qrcode "https://linkx.tr" "size" 240 "style" "dot" "color" "#1e40af" }}
```

---

## License

MIT License — see [LICENSE](LICENSE).
