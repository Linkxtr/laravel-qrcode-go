package qrcode

import (
	"fmt"

	skip2 "github.com/skip2/go-qrcode"
)

// Matrix represents the 2D dark/light module grid of a QR code without quiet-zone border.
type Matrix struct {
	Width   int
	modules []bool
}

// IsDark reports whether the module at (x, y) is dark.
func (m *Matrix) IsDark(x, y int) bool {
	if x < 0 || y < 0 || x >= m.Width || y >= m.Width {
		return false
	}
	return m.modules[y*m.Width+x]
}

// IsFinder reports whether (x, y) lies inside one of the three 7x7 corner finder patterns.
func (m *Matrix) IsFinder(x, y int) bool {
	w := m.Width
	topLeft := x < 7 && y < 7
	bottomLeft := x < 7 && y >= max(0, w-7)
	topRight := x >= max(0, w-7) && y < 7
	return topLeft || bottomLeft || topRight
}

// EncodeMatrix encodes payload into a pure-Go 2D QR Matrix at the requested ErrorCorrectionLevel.
func EncodeMatrix(payload string, ec ErrorCorrectionLevel) (*Matrix, error) {
	level, err := mapSkip2Level(ec)
	if err != nil {
		return nil, err
	}

	qr, err := skip2.New(payload, level)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGenerationFailed, err)
	}
	qr.DisableBorder = true

	bitmap := qr.Bitmap()
	width := len(bitmap)
	modules := make([]bool, width*width)
	for y := 0; y < width; y++ {
		copy(modules[y*width:(y+1)*width], bitmap[y])
	}
	return &Matrix{Width: width, modules: modules}, nil
}

func mapSkip2Level(ec ErrorCorrectionLevel) (skip2.RecoveryLevel, error) {
	switch ec {
	case ErrorLow, "":
		return skip2.Low, nil
	case ErrorMedium:
		return skip2.Medium, nil
	case ErrorQuartile:
		return skip2.High, nil // skip2.High is Level Q (25%)
	case ErrorHigh:
		return skip2.Highest, nil // skip2.Highest is Level H (30%)
	default:
		return skip2.Low, fmt.Errorf("%w %q", ErrInvalidErrorCorrection, ec)
	}
}
