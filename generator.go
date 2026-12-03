package qrcode

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"os"
	"time"
)

// Generator is an immutable, concurrency-safe fluent QR code builder.
// Every setter returns a cloned Generator so a shared base instance never leaks
// configuration changes across goroutines or HTTP requests.
type Generator struct {
	config     Config
	pendingErr error
}

// New creates a Generator with default configuration.
func New() *Generator {
	return &Generator{config: DefaultConfig()}
}

// FromConfig creates a Generator seeded from an existing Config.
func FromConfig(cfg Config) *Generator {
	return &Generator{config: cfg.Clone()}
}

// WithSize creates a Generator with the given output pixel size.
func WithSize(size int) *Generator {
	return New().Size(size)
}

// WithFormat creates a Generator with the given output Format.
func WithFormat(format Format) *Generator {
	return New().Format(format)
}

// Quick generates an SVG QR code for text using default settings.
func Quick(text string) (*Result, error) {
	return New().Generate(text)
}

// Config returns a copy of the Generator's underlying Config.
func (g *Generator) Config() Config {
	return g.config.Clone()
}

// Err returns the first deferred configuration error recorded during chaining, if any.
func (g *Generator) Err() error { return g.pendingErr }

// CacheKey returns the deterministic cache key for this Generator's configuration and payload.
func (g *Generator) CacheKey(payload string) string {
	return computeCacheKey(g.config, payload)
}

func (g *Generator) clone() *Generator {
	return &Generator{
		config:     g.config.Clone(),
		pendingErr: g.pendingErr,
	}
}

func (g *Generator) recordErr(err error) {
	if g.pendingErr == nil {
		g.pendingErr = err
	}
}

// Size sets the output width and height in pixels (size > 0).
func (g *Generator) Size(size int) *Generator {
	next := g.clone()
	if size <= 0 {
		next.recordErr(fmt.Errorf("%w: got %d", ErrInvalidSize, size))
	} else {
		next.config.Size = size
	}
	return next
}

// Margin sets the quiet-zone margin in modules (margin >= 0).
func (g *Generator) Margin(margin int) *Generator {
	next := g.clone()
	if margin < 0 {
		next.recordErr(fmt.Errorf("%w: got %d", ErrInvalidMargin, margin))
	} else {
		next.config.Margin = margin
	}
	return next
}

// Format sets the output image Format.
func (g *Generator) Format(format Format) *Generator {
	next := g.clone()
	if _, err := ParseFormat(string(format)); err != nil {
		next.recordErr(err)
	} else {
		next.config.Format = format
	}
	return next
}

// ErrorCorrection sets the QR ErrorCorrectionLevel.
func (g *Generator) ErrorCorrection(level ErrorCorrectionLevel) *Generator {
	next := g.clone()
	if _, err := ParseErrorCorrectionLevel(string(level)); err != nil {
		next.recordErr(err)
	} else {
		next.config.ErrorCorrection = level
	}
	return next
}

// Style sets the data module Style and optional scale factor in (0.0, 1.0].
func (g *Generator) Style(style Style, styleSize ...float64) *Generator {
	next := g.clone()
	next.config.Style = style
	if len(styleSize) > 0 {
		scale := styleSize[0]
		if math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0.0 || scale > 1.0 {
			next.recordErr(fmt.Errorf("%w: got %v", ErrInvalidStyleSize, scale))
		} else {
			next.config.StyleSize = scale
		}
	}
	return next
}

// Eye sets the outer corner finder pattern EyeStyle.
func (g *Generator) Eye(style EyeStyle) *Generator {
	next := g.clone()
	next.config.EyeStyle = style
	return next
}

// InternalEye sets a separate inner eye EyeStyle for composite corner eyes.
func (g *Generator) InternalEye(style EyeStyle) *Generator {
	next := g.clone()
	v := style
	next.config.InternalEyeStyle = &v
	return next
}

// RGB switches the active color model to ColorModelRGB and converts existing colors.
func (g *Generator) RGB() *Generator {
	next := g.clone()
	next.config.ColorModel = ColorModelRGB
	next.config.Color = next.config.Color.ToRGB()
	next.config.BackgroundColor = next.config.BackgroundColor.ToRGB()
	return next
}

// CMYK switches the active color model to ColorModelCMYK and converts existing colors.
func (g *Generator) CMYK() *Generator {
	next := g.clone()
	next.config.ColorModel = ColorModelCMYK
	next.config.Color = next.config.Color.ToCMYK()
	next.config.BackgroundColor = next.config.BackgroundColor.ToCMYK()
	return next
}

// Gray sets grayscale foreground (0..100) and optional background (0..100, default 100 white).
func (g *Generator) Gray(fg uint8, bg ...uint8) *Generator {
	next := g.clone()
	fgColor, err := NewGray(fg)
	if err != nil {
		next.recordErr(err)
	} else {
		next.config.Color = fgColor
	}

	bgVal := uint8(100)
	if len(bg) > 0 {
		bgVal = bg[0]
	}
	bgColor, err := NewGray(bgVal)
	if err != nil {
		next.recordErr(err)
	} else {
		next.config.BackgroundColor = bgColor
	}
	next.config.ColorModel = ColorModelGray
	return next
}

// Color sets the foreground ColorValue.
func (g *Generator) Color(color ColorValue) *Generator {
	next := g.clone()
	if color != nil {
		next.config.Color = color
	}
	return next
}

// BackgroundColor sets the background ColorValue.
func (g *Generator) BackgroundColor(color ColorValue) *Generator {
	next := g.clone()
	if color != nil {
		next.config.BackgroundColor = color
	}
	return next
}

// Gradient applies a foreground color gradient across QR modules.
func (g *Generator) Gradient(start, end RGB, gradientType GradientType) *Generator {
	next := g.clone()
	next.config.Gradient = &GradientConfig{
		Start:        start,
		End:          end,
		GradientType: gradientType,
	}
	return next
}

// EyeColor sets custom outer (and optional inner) colors for eyeNumber (0=top-left, 1=bottom-left, 2=top-right).
func (g *Generator) EyeColor(eyeNumber int, outer RGB, inner ...RGB) *Generator {
	next := g.clone()
	if eyeNumber < 0 || eyeNumber > 2 {
		next.recordErr(fmt.Errorf("%w: got %d", ErrInvalidEyeNumber, eyeNumber))
		return next
	}
	ec := &EyeColorConfig{Outer: outer}
	if len(inner) > 0 {
		v := inner[0]
		ec.Inner = &v
	}
	next.config.EyeColors[eyeNumber] = ec
	return next
}

// Merge loads a raster logo image from path and overlays it centered at pct (0.01..0.50).
func (g *Generator) Merge(path string, pct float64) *Generator {
	data, err := os.ReadFile(path)
	if err != nil {
		next := g.clone()
		next.recordErr(fmt.Errorf("%w: failed to read merge image %q: %v", ErrInvalidMergeImage, path, err))
		return next
	}
	return g.MergeBytes(data, pct)
}

// MergeBytes validates and overlays raw raster logo bytes centered at pct (0.01..0.50).
func (g *Generator) MergeBytes(data []byte, pct float64) *Generator {
	next := g.clone()
	if math.IsNaN(pct) || math.IsInf(pct, 0) || pct < 0.01 || pct > 0.50 {
		next.recordErr(fmt.Errorf("%w: got %v", ErrInvalidMergePercentage, pct))
		return next
	}
	if _, formatName, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		next.recordErr(fmt.Errorf("%w: %v", ErrInvalidMergeImage, err))
		return next
	} else if _, ok := mergeMimeType(formatName); !ok {
		next.recordErr(fmt.Errorf("%w: unsupported image format %q", ErrInvalidMergeImage, formatName))
		return next
	}
	next.config.Merge = &MergeConfig{
		Data:       bytes.Clone(data),
		Percentage: pct,
	}
	return next
}

// Cache enables in-memory caching for generated QR codes with the specified TTL.
func (g *Generator) Cache(ttl time.Duration) *Generator {
	next := g.clone()
	next.config.CacheEnabled = true
	t := ttl
	next.config.CacheTTL = &t
	return next
}

// CacheStore configures the named Laravel cache store used by laravelqr.GenerateCached.
func (g *Generator) CacheStore(name string) *Generator {
	next := g.clone()
	next.config.CacheStore = name
	return next
}

// WithoutCache disables caching for this Generator.
func (g *Generator) WithoutCache() *Generator {
	next := g.clone()
	next.config.CacheEnabled = false
	return next
}

// Generate encodes payload and renders the QR code into a Result.
func (g *Generator) Generate(payload string) (*Result, error) {
	if g.pendingErr != nil {
		return nil, g.pendingErr
	}
	return globalCache.GetOrRender(g.config, payload)
}

// GenerateToFile generates a QR code for payload and writes it directly to path.
func (g *Generator) GenerateToFile(payload, path string) (*Result, error) {
	res, err := g.Generate(payload)
	if err != nil {
		return nil, err
	}
	if err := res.SaveToFile(path); err != nil {
		return nil, err
	}
	return res, nil
}

// GenerateData resolves dt's payload and generates its QR code.
func (g *Generator) GenerateData(dt DataType) (*Result, error) {
	if dt == nil {
		return nil, wrapDataTypeErr("DataType", "nil DataType provided")
	}
	payload, err := dt.Payload()
	if err != nil {
		return nil, err
	}
	return g.Generate(payload)
}

// WiFi generates a Wi-Fi credentials QR code.
func (g *Generator) WiFi(data *WiFi) (*Result, error) { return g.GenerateData(data) }

// VCard generates a vCard 3.0 contact QR code.
func (g *Generator) VCard(data *VCard) (*Result, error) { return g.GenerateData(data) }

// MeCard generates a MeCard contact QR code.
func (g *Generator) MeCard(data *MeCard) (*Result, error) { return g.GenerateData(data) }

// Email generates a mailto: email QR code.
func (g *Generator) Email(data *Email) (*Result, error) { return g.GenerateData(data) }

// SMS generates an sms: message QR code.
func (g *Generator) SMS(data *SMS) (*Result, error) { return g.GenerateData(data) }

// PhoneNumber generates a tel: phone number QR code.
func (g *Generator) PhoneNumber(data *PhoneNumber) (*Result, error) { return g.GenerateData(data) }

// WhatsApp generates a WhatsApp click-to-chat QR code.
func (g *Generator) WhatsApp(data *WhatsApp) (*Result, error) { return g.GenerateData(data) }

// Telegram generates a Telegram profile link QR code.
func (g *Generator) Telegram(data *Telegram) (*Result, error) { return g.GenerateData(data) }

// Geo generates a geo: coordinate QR code.
func (g *Generator) Geo(data *Geo) (*Result, error) { return g.GenerateData(data) }

// BTC generates a BIP-21 Bitcoin payment QR code.
func (g *Generator) BTC(data *BTC) (*Result, error) { return g.GenerateData(data) }

// Ethereum generates an EIP-681 Ethereum payment QR code.
func (g *Generator) Ethereum(data *Ethereum) (*Result, error) { return g.GenerateData(data) }

// CalendarEvent generates an iCalendar VCALENDAR/VEVENT QR code.
func (g *Generator) CalendarEvent(data *CalendarEvent) (*Result, error) { return g.GenerateData(data) }
