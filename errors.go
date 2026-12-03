// Package qrcode provides a pure-Go QR code generator with immutable fluent
// builders, 12 structured payload data types, SVG/PNG/WebP/JPEG/BMP/EPS
// renderers, logo merging, and thread-safe TTL caching.
package qrcode

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidSize indicates a non-positive pixel size.
	ErrInvalidSize = errors.New("qrcode: size must be greater than 0")
	// ErrInvalidMargin indicates a negative quiet-zone margin.
	ErrInvalidMargin = errors.New("qrcode: margin must be >= 0")
	// ErrInvalidStyleSize indicates a module style scale factor outside (0.0, 1.0].
	ErrInvalidStyleSize = errors.New("qrcode: style size must be between 0.0 (exclusive) and 1.0 (inclusive)")
	// ErrInvalidFormat indicates an unsupported output format.
	ErrInvalidFormat = errors.New("qrcode: unsupported format")
	// ErrInvalidErrorCorrection indicates an invalid QR error correction level.
	ErrInvalidErrorCorrection = errors.New("qrcode: invalid error correction level")
	// ErrInvalidStyle indicates an invalid module style.
	ErrInvalidStyle = errors.New("qrcode: invalid module style")
	// ErrInvalidEyeStyle indicates an invalid finder eye style.
	ErrInvalidEyeStyle = errors.New("qrcode: invalid eye style")
	// ErrInvalidGradientType indicates an invalid gradient type.
	ErrInvalidGradientType = errors.New("qrcode: invalid gradient type")
	// ErrInvalidColorModel indicates an invalid color model.
	ErrInvalidColorModel = errors.New("qrcode: invalid color model")
	// ErrInvalidHexColor indicates a malformed hex color string.
	ErrInvalidHexColor = errors.New("qrcode: invalid hex color")
	// ErrInvalidColorFormat indicates a malformed color string.
	ErrInvalidColorFormat = errors.New("qrcode: invalid color format")
	// ErrInvalidColorChannel indicates an out-of-range color channel value.
	ErrInvalidColorChannel = errors.New("qrcode: invalid color channel value")
	// ErrInvalidEyeNumber indicates an eye index outside 0..2.
	ErrInvalidEyeNumber = errors.New("qrcode: eye index must be 0, 1, or 2")
	// ErrInvalidMergePercentage indicates a merge percentage outside 0.01..0.50.
	ErrInvalidMergePercentage = errors.New("qrcode: merge percentage must be between 0.01 and 0.50")
	// ErrInvalidMergeImage indicates unreadable or unsupported logo image bytes.
	ErrInvalidMergeImage = errors.New("qrcode: invalid merge image")
	// ErrInvalidDataTypeArgument indicates invalid structured data-type input.
	ErrInvalidDataTypeArgument = errors.New("qrcode: invalid data type argument")
	// ErrGenerationFailed indicates QR matrix encoding failure.
	ErrGenerationFailed = errors.New("qrcode: matrix encoding failed")
	// ErrRenderFailed indicates output rendering or encoding failure.
	ErrRenderFailed = errors.New("qrcode: rendering failed")
	// ErrCannotWriteFile indicates a filesystem write failure.
	ErrCannotWriteFile = errors.New("qrcode: cannot write file")
)

func wrapDataTypeErr(dataType, msg string) error {
	return fmt.Errorf("%w (%s): %s", ErrInvalidDataTypeArgument, dataType, msg)
}
