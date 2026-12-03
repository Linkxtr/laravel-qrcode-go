package qrcode

import (
	"bytes"
	"time"
)

// GradientConfig describes a foreground gradient applied across QR modules.
type GradientConfig struct {
	Start        RGB          `json:"start"`
	End          RGB          `json:"end"`
	GradientType GradientType `json:"gradient_type"`
}

// EyeColorConfig overrides colors for a single corner finder eye (0, 1, or 2).
type EyeColorConfig struct {
	Outer RGB  `json:"outer"`
	Inner *RGB `json:"inner,omitempty"`
}

// MergeConfig describes a centered raster logo overlay.
type MergeConfig struct {
	Data       []byte  `json:"data"`
	Percentage float64 `json:"percentage"`
}

// Config holds immutable-friendly settings for QR code generation.
type Config struct {
	Size             int                  `json:"size"`
	Margin           int                  `json:"margin"`
	Format           Format               `json:"format"`
	ErrorCorrection  ErrorCorrectionLevel `json:"error_correction"`
	Style            Style                `json:"style"`
	StyleSize        float64              `json:"style_size"`
	EyeStyle         EyeStyle             `json:"eye_style"`
	InternalEyeStyle *EyeStyle            `json:"internal_eye_style,omitempty"`
	Color            ColorValue           `json:"color"`
	BackgroundColor  ColorValue           `json:"background_color"`
	Gradient         *GradientConfig      `json:"gradient,omitempty"`
	EyeColors        [3]*EyeColorConfig   `json:"eye_colors,omitempty"`
	ColorModel       ColorModel           `json:"color_model"`
	Merge            *MergeConfig         `json:"merge,omitempty"`
	CacheTTL         *time.Duration       `json:"cache_ttl,omitempty"`
	CacheEnabled     bool                 `json:"cache_enabled"`
	CacheStore       string               `json:"cache_store,omitempty"`
}

// DefaultConfig returns the default QR code configuration matching linkxtr-qrcode.
func DefaultConfig() Config {
	return Config{
		Size:            200,
		Margin:          1,
		Format:          FormatSVG,
		ErrorCorrection: ErrorLow,
		Style:           StyleSquare,
		StyleSize:       0.5,
		EyeStyle:        EyeSquare,
		Color:           NewRGB(0, 0, 0),
		BackgroundColor: NewRGB(255, 255, 255),
		ColorModel:      ColorModelRGB,
	}
}

// Clone returns a deep copy of c so pointer/slice fields cannot alias across builders.
func (c Config) Clone() Config {
	out := c
	if c.InternalEyeStyle != nil {
		v := *c.InternalEyeStyle
		out.InternalEyeStyle = &v
	}
	if c.Gradient != nil {
		g := *c.Gradient
		out.Gradient = &g
	}
	for i := range c.EyeColors {
		if c.EyeColors[i] != nil {
			ec := *c.EyeColors[i]
			if ec.Inner != nil {
				inner := *ec.Inner
				ec.Inner = &inner
			}
			out.EyeColors[i] = &ec
		}
	}
	if c.Merge != nil {
		out.Merge = &MergeConfig{
			Data:       bytes.Clone(c.Merge.Data),
			Percentage: c.Merge.Percentage,
		}
	}
	if c.CacheTTL != nil {
		ttl := *c.CacheTTL
		out.CacheTTL = &ttl
	}
	if out.Color == nil {
		out.Color = NewRGB(0, 0, 0)
	}
	if out.BackgroundColor == nil {
		out.BackgroundColor = NewRGB(255, 255, 255)
	}
	return out
}
