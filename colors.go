package qrcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ColorValue represents a color in RGB, CMYK, or Grayscale space.
type ColorValue interface {
	ToRGB() RGB
	ToCMYK() CMYK
	ToGray() Gray
	ToCSS() string
	Alpha() uint8
	colorModelTag() uint8
}

// RGB represents an RGB color with 0..255 channels and 0..100 alpha percentage.
type RGB struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
	A uint8 `json:"a"`
}

// NewRGB creates an opaque RGB color (A = 100).
func NewRGB(r, g, b uint8) RGB {
	return RGB{R: r, G: g, B: b, A: 100}
}

// NewRGBA creates an RGB color with alpha in 0..100.
func NewRGBA(r, g, b, a uint8) (RGB, error) {
	if a > 100 {
		return RGB{}, fmt.Errorf("%w: Alpha must be between 0 and 100, got %d", ErrInvalidColorChannel, a)
	}
	return RGB{R: r, G: g, B: b, A: a}, nil
}

// ParseHex parses a 3-, 6-, or 8-character hex color with or without leading '#'.
func ParseHex(raw string) (RGB, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if !isHexDigits(clean) {
		return RGB{}, fmt.Errorf("%w %q; expected #RGB, #RRGGBB, or #RRGGBBAA", ErrInvalidHexColor, raw)
	}

	switch len(clean) {
	case 3:
		expanded := string([]byte{
			clean[0], clean[0],
			clean[1], clean[1],
			clean[2], clean[2],
		})
		return parseHexBytes(expanded, 100, raw)
	case 6:
		return parseHexBytes(clean, 100, raw)
	case 8:
		alphaByte, err := strconv.ParseUint(clean[6:8], 16, 8)
		if err != nil {
			return RGB{}, fmt.Errorf("%w %q", ErrInvalidHexColor, raw)
		}
		alphaPct := uint8(math.Round(float64(alphaByte) / 255.0 * 100.0))
		return parseHexBytes(clean[:6], alphaPct, raw)
	default:
		return RGB{}, fmt.Errorf("%w %q; expected 3, 6, or 8 hex digits", ErrInvalidHexColor, raw)
	}
}

func parseHexBytes(sixHex string, alpha uint8, original string) (RGB, error) {
	r, errR := strconv.ParseUint(sixHex[0:2], 16, 8)
	g, errG := strconv.ParseUint(sixHex[2:4], 16, 8)
	b, errB := strconv.ParseUint(sixHex[4:6], 16, 8)
	if errR != nil || errG != nil || errB != nil {
		return RGB{}, fmt.Errorf("%w %q", ErrInvalidHexColor, original)
	}
	return RGB{R: uint8(r), G: uint8(g), B: uint8(b), A: alpha}, nil
}

func isHexDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ParseRGB parses either a hex string (#RGB/#RRGGBB/#RRGGBBAA) or CSV "r,g,b[,a]".
func ParseRGB(raw string) (RGB, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "#") || isHexDigits(trimmed) {
		return ParseHex(trimmed)
	}
	if strings.Contains(trimmed, ",") {
		return parseRGBCSV(trimmed)
	}
	return RGB{}, fmt.Errorf("%w %q; expected hex (#RRGGBB) or CSV (r,g,b[,a])", ErrInvalidColorFormat, raw)
}

func parseRGBCSV(csv string) (RGB, error) {
	parts := strings.Split(csv, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return RGB{}, fmt.Errorf("%w %q; expected 3 or 4 comma-separated channels", ErrInvalidColorFormat, csv)
	}
	r, err := parseChannel(parts[0], "Red", 255)
	if err != nil {
		return RGB{}, err
	}
	g, err := parseChannel(parts[1], "Green", 255)
	if err != nil {
		return RGB{}, err
	}
	b, err := parseChannel(parts[2], "Blue", 255)
	if err != nil {
		return RGB{}, err
	}
	a := uint8(100)
	if len(parts) == 4 {
		a, err = parseChannel(parts[3], "Alpha", 100)
		if err != nil {
			return RGB{}, err
		}
	}
	return NewRGBA(r, g, b, a)
}

func parseChannel(raw, channel string, maxVal int) (uint8, error) {
	val, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%w %q", ErrInvalidColorFormat, raw)
	}
	if val < 0 || val > maxVal {
		return 0, fmt.Errorf("%w: %s must be between 0 and %d, got %d", ErrInvalidColorChannel, channel, maxVal, val)
	}
	return uint8(val), nil
}

// ToHex formats the RGB color as lowercase #rrggbb.
func (c RGB) ToHex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// ToCSS formats as rgb(r, g, b) when opaque or rgba(r, g, b, alpha) when translucent.
func (c RGB) ToCSS() string {
	if c.A >= 100 {
		return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", c.R, c.G, c.B, float64(c.A)/100.0)
}

// ToRGB returns c itself.
func (c RGB) ToRGB() RGB { return c }

// ToCMYK converts RGB to CMYK percentages.
func (c RGB) ToCMYK() CMYK {
	if c.R == 0 && c.G == 0 && c.B == 0 {
		return CMYK{K: 100, A: c.A}
	}
	cyan := 1.0 - float64(c.R)/255.0
	magenta := 1.0 - float64(c.G)/255.0
	yellow := 1.0 - float64(c.B)/255.0
	k := math.Min(cyan, math.Min(magenta, yellow))

	return CMYK{
		C: uint8(math.Round(100.0 * (cyan - k) / (1.0 - k))),
		M: uint8(math.Round(100.0 * (magenta - k) / (1.0 - k))),
		Y: uint8(math.Round(100.0 * (yellow - k) / (1.0 - k))),
		K: uint8(math.Round(100.0 * k)),
		A: c.A,
	}
}

// ToGray converts RGB to Gray using ITU-R BT.601 luminance.
func (c RGB) ToGray() Gray {
	lum := float64(c.R)*0.299 + float64(c.G)*0.587 + float64(c.B)*0.114
	return Gray{
		Value: uint8(math.Round((lum / 255.0) * 100.0)),
		A:     c.A,
	}
}

// Alpha returns the 0..100 alpha percentage.
func (c RGB) Alpha() uint8         { return c.A }
func (c RGB) colorModelTag() uint8 { return 0 }

// CMYK represents a CMYK color with channels and alpha in 0..100.
type CMYK struct {
	C uint8 `json:"c"`
	M uint8 `json:"m"`
	Y uint8 `json:"y"`
	K uint8 `json:"k"`
	A uint8 `json:"a"`
}

// NewCMYK creates an opaque CMYK color, validating each channel is in 0..100.
func NewCMYK(c, m, y, k uint8) (CMYK, error) {
	return NewCMYKA(c, m, y, k, 100)
}

// NewCMYKA creates a CMYK color with alpha in 0..100.
func NewCMYKA(c, m, y, k, a uint8) (CMYK, error) {
	for _, ch := range []struct {
		name string
		val  uint8
	}{
		{"Cyan", c},
		{"Magenta", m},
		{"Yellow", y},
		{"Black", k},
		{"Alpha", a},
	} {
		if ch.val > 100 {
			return CMYK{}, fmt.Errorf("%w: %s must be between 0 and 100, got %d", ErrInvalidColorChannel, ch.name, ch.val)
		}
	}
	return CMYK{C: c, M: m, Y: y, K: k, A: a}, nil
}

// ToRGB converts CMYK to RGB.
func (c CMYK) ToRGB() RGB {
	cyan := float64(c.C) / 100.0
	magenta := float64(c.M) / 100.0
	yellow := float64(c.Y) / 100.0
	k := float64(c.K) / 100.0
	return RGB{
		R: uint8(math.Round(255.0 * (1.0 - cyan) * (1.0 - k))),
		G: uint8(math.Round(255.0 * (1.0 - magenta) * (1.0 - k))),
		B: uint8(math.Round(255.0 * (1.0 - yellow) * (1.0 - k))),
		A: c.A,
	}
}

// ToCMYK returns c itself.
func (c CMYK) ToCMYK() CMYK { return c }

// ToGray converts CMYK to Gray via RGB luminance.
func (c CMYK) ToGray() Gray { return c.ToRGB().ToGray() }

// ToCSS formats as CSS rgb/rgba string.
func (c CMYK) ToCSS() string { return c.ToRGB().ToCSS() }

// Alpha returns the 0..100 alpha percentage.
func (c CMYK) Alpha() uint8         { return c.A }
func (c CMYK) colorModelTag() uint8 { return 1 }

// Gray represents a grayscale color (0 = black, 100 = white) with alpha in 0..100.
type Gray struct {
	Value uint8 `json:"value"`
	A     uint8 `json:"a"`
}

// NewGray creates an opaque Gray color in 0..100.
func NewGray(v uint8) (Gray, error) {
	return NewGrayA(v, 100)
}

// NewGrayA creates a Gray color with alpha in 0..100.
func NewGrayA(v, a uint8) (Gray, error) {
	if v > 100 {
		return Gray{}, fmt.Errorf("%w: Gray must be between 0 and 100, got %d", ErrInvalidColorChannel, v)
	}
	if a > 100 {
		return Gray{}, fmt.Errorf("%w: Alpha must be between 0 and 100, got %d", ErrInvalidColorChannel, a)
	}
	return Gray{Value: v, A: a}, nil
}

// ToRGB converts Gray to RGB.
func (g Gray) ToRGB() RGB {
	v := uint8(math.Round((float64(g.Value) / 100.0) * 255.0))
	return RGB{R: v, G: v, B: v, A: g.A}
}

// ToCMYK converts Gray to CMYK.
func (g Gray) ToCMYK() CMYK {
	return CMYK{K: 100 - g.Value, A: g.A}
}

// ToGray returns g itself.
func (g Gray) ToGray() Gray { return g }

// ToCSS formats as CSS rgb/rgba string.
func (g Gray) ToCSS() string { return g.ToRGB().ToCSS() }

// Alpha returns the 0..100 alpha percentage.
func (g Gray) Alpha() uint8         { return g.A }
func (g Gray) colorModelTag() uint8 { return 2 }
