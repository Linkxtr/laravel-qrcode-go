package qrcode

import (
	"bytes"
	"fmt"
	"image"
	"math"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// MergeLogo holds a decoded center overlay logo and its computed placement box.
type MergeLogo struct {
	Image        image.Image
	MimeType     string
	TargetWidth  float64
	TargetHeight float64
	X            float64
	Y            float64
}

// InspectMergeLogo validates merge percentage & image bytes and calculates placement.
func InspectMergeLogo(merge *MergeConfig, canvasSize int) (*MergeLogo, error) {
	if merge == nil {
		return nil, nil
	}
	if math.IsNaN(merge.Percentage) || math.IsInf(merge.Percentage, 0) || merge.Percentage < 0.01 || merge.Percentage > 0.50 {
		return nil, fmt.Errorf("%w: got %v", ErrInvalidMergePercentage, merge.Percentage)
	}

	decoded, formatName, err := image.Decode(bytes.NewReader(merge.Data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMergeImage, err)
	}

	mimeType, ok := mergeMimeType(formatName)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported format %q", ErrInvalidMergeImage, formatName)
	}

	bounds := decoded.Bounds()
	logoW := float64(bounds.Dx())
	logoH := float64(bounds.Dy())
	if logoW <= 0 || logoH <= 0 {
		return nil, fmt.Errorf("%w: zero dimensions", ErrInvalidMergeImage)
	}

	canvas := float64(canvasSize)
	boxSize := canvas * merge.Percentage
	scale := math.Min(boxSize/logoW, boxSize/logoH)
	targetW := math.Max(1.0, logoW*scale)
	targetH := math.Max(1.0, logoH*scale)

	return &MergeLogo{
		Image:        decoded,
		MimeType:     mimeType,
		TargetWidth:  targetW,
		TargetHeight: targetH,
		X:            (canvas - targetW) / 2.0,
		Y:            (canvas - targetH) / 2.0,
	}, nil
}

func mergeMimeType(formatName string) (string, bool) {
	switch formatName {
	case "png":
		return "image/png", true
	case "jpeg":
		return "image/jpeg", true
	case "webp":
		return "image/webp", true
	case "bmp":
		return "image/bmp", true
	case "gif":
		return "image/gif", true
	default:
		return "", false
	}
}
