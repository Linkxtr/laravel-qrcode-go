package qrcode

import (
	"fmt"
	"strings"
)

// Format identifies the output encoding of a generated QR code.
type Format string

const (
	// FormatSVG renders Scalable Vector Graphics (default).
	FormatSVG Format = "svg"
	// FormatPNG renders Portable Network Graphics.
	FormatPNG Format = "png"
	// FormatEPS renders Encapsulated PostScript (%!PS-Adobe-3.0 EPSF-3.0).
	FormatEPS Format = "eps"
	// FormatWEBP renders lossless WebP raster images.
	FormatWEBP Format = "webp"
	// FormatJPEG renders JPEG raster images.
	FormatJPEG Format = "jpeg"
	// FormatBMP renders Windows Bitmap raster images.
	FormatBMP Format = "bmp"
)

// ParseFormat parses a format name case-insensitively (accepts "jpg" for JPEG).
func ParseFormat(raw string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "svg":
		return FormatSVG, nil
	case "png":
		return FormatPNG, nil
	case "eps":
		return FormatEPS, nil
	case "webp":
		return FormatWEBP, nil
	case "jpeg", "jpg":
		return FormatJPEG, nil
	case "bmp":
		return FormatBMP, nil
	default:
		return "", fmt.Errorf("%w %q; expected one of svg, png, eps, webp, jpeg, bmp", ErrInvalidFormat, raw)
	}
}

// String returns the canonical lowercase format name.
func (f Format) String() string { return string(f) }

// MimeType returns the HTTP Content-Type MIME type for the format.
func (f Format) MimeType() string {
	switch f {
	case FormatSVG:
		return "image/svg+xml"
	case FormatPNG:
		return "image/png"
	case FormatEPS:
		return "application/postscript"
	case FormatWEBP:
		return "image/webp"
	case FormatJPEG:
		return "image/jpeg"
	case FormatBMP:
		return "image/bmp"
	default:
		return "application/octet-stream"
	}
}

// ErrorCorrectionLevel controls QR redundancy capacity.
type ErrorCorrectionLevel string

const (
	// ErrorLow provides ~7% recovery capacity (default).
	ErrorLow ErrorCorrectionLevel = "L"
	// ErrorMedium provides ~15% recovery capacity.
	ErrorMedium ErrorCorrectionLevel = "M"
	// ErrorQuartile provides ~25% recovery capacity.
	ErrorQuartile ErrorCorrectionLevel = "Q"
	// ErrorHigh provides ~30% recovery capacity (recommended for logo merge).
	ErrorHigh ErrorCorrectionLevel = "H"
)

// ParseErrorCorrectionLevel parses L/M/Q/H or low/medium/quartile/high.
func ParseErrorCorrectionLevel(raw string) (ErrorCorrectionLevel, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "L", "LOW":
		return ErrorLow, nil
	case "M", "MEDIUM":
		return ErrorMedium, nil
	case "Q", "QUARTILE":
		return ErrorQuartile, nil
	case "H", "HIGH":
		return ErrorHigh, nil
	default:
		return "", fmt.Errorf("%w %q; expected L, M, Q, or H", ErrInvalidErrorCorrection, raw)
	}
}

// String returns the single-letter QR error correction code.
func (e ErrorCorrectionLevel) String() string { return string(e) }

// Style controls the shape of QR data modules.
type Style string

const (
	// StyleSquare renders classic square modules (default).
	StyleSquare Style = "square"
	// StyleDot renders circular modules scaled by StyleSize.
	StyleDot Style = "dot"
	// StyleRound renders rounded-corner square modules scaled by StyleSize.
	StyleRound Style = "round"
)

// ParseStyle parses a data module style name.
func ParseStyle(raw string) (Style, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "square":
		return StyleSquare, nil
	case "dot":
		return StyleDot, nil
	case "round":
		return StyleRound, nil
	default:
		return "", fmt.Errorf("%w %q; expected square, dot, or round", ErrInvalidStyle, raw)
	}
}

// String returns the lowercase style name.
func (s Style) String() string { return string(s) }

// EyeStyle controls the shape of the three corner finder patterns (eyes).
type EyeStyle string

const (
	// EyeSquare renders standard square finder eyes (default).
	EyeSquare EyeStyle = "square"
	// EyeCircle renders circular finder eyes.
	EyeCircle EyeStyle = "circle"
	// EyeRounded renders rounded-corner finder eyes.
	EyeRounded EyeStyle = "rounded"
)

// ParseEyeStyle parses an eye style name (also accepts "pointy" as EyeRounded).
func ParseEyeStyle(raw string) (EyeStyle, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "square":
		return EyeSquare, nil
	case "circle":
		return EyeCircle, nil
	case "rounded", "pointy":
		return EyeRounded, nil
	default:
		return "", fmt.Errorf("%w %q; expected square, circle, or rounded", ErrInvalidEyeStyle, raw)
	}
}

// String returns the lowercase eye style name.
func (e EyeStyle) String() string { return string(e) }

// GradientType specifies the geometry of foreground gradients.
type GradientType string

const (
	// GradientVertical transitions from top to bottom.
	GradientVertical GradientType = "vertical"
	// GradientHorizontal transitions from left to right.
	GradientHorizontal GradientType = "horizontal"
	// GradientDiagonal transitions from top-left to bottom-right.
	GradientDiagonal GradientType = "diagonal"
	// GradientInverseDiagonal transitions from bottom-left to top-right.
	GradientInverseDiagonal GradientType = "inverse_diagonal"
	// GradientRadial transitions outward from the center.
	GradientRadial GradientType = "radial"
)

// ParseGradientType parses a gradient geometry name.
func ParseGradientType(raw string) (GradientType, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "vertical":
		return GradientVertical, nil
	case "horizontal":
		return GradientHorizontal, nil
	case "diagonal":
		return GradientDiagonal, nil
	case "inverse_diagonal", "inverse-diagonal", "inversediagonal":
		return GradientInverseDiagonal, nil
	case "radial":
		return GradientRadial, nil
	default:
		return "", fmt.Errorf("%w %q; expected vertical, horizontal, diagonal, inverse_diagonal, or radial", ErrInvalidGradientType, raw)
	}
}

// String returns the snake_case gradient type name.
func (g GradientType) String() string { return string(g) }

// ColorModel identifies the active color space for configuration and EPS output.
type ColorModel string

const (
	// ColorModelRGB uses Red, Green, Blue channels.
	ColorModelRGB ColorModel = "rgb"
	// ColorModelCMYK uses Cyan, Magenta, Yellow, Key channels (0..100).
	ColorModelCMYK ColorModel = "cmyk"
	// ColorModelGray uses Grayscale luminance (0=black, 100=white).
	ColorModelGray ColorModel = "gray"
)

// ParseColorModel parses a color model name ("rgb", "cmyk", or "gray"/"grey"/"grayscale").
func ParseColorModel(raw string) (ColorModel, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rgb":
		return ColorModelRGB, nil
	case "cmyk":
		return ColorModelCMYK, nil
	case "gray", "grey", "grayscale", "greyscale":
		return ColorModelGray, nil
	default:
		return "", fmt.Errorf("%w %q; expected rgb, cmyk, or gray", ErrInvalidColorModel, raw)
	}
}

// String returns the lowercase color model name.
func (c ColorModel) String() string { return string(c) }
