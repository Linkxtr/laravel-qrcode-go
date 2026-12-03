package qrcode

import (
	"fmt"
	"math"
)

func renderConfig(cfg Config, payload string) (*Result, error) {
	if cfg.Size <= 0 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidSize, cfg.Size)
	}
	if cfg.Margin < 0 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidMargin, cfg.Margin)
	}
	if math.IsNaN(cfg.StyleSize) || math.IsInf(cfg.StyleSize, 0) || cfg.StyleSize <= 0.0 || cfg.StyleSize > 1.0 {
		return nil, fmt.Errorf("%w: got %v", ErrInvalidStyleSize, cfg.StyleSize)
	}

	matrix, err := EncodeMatrix(payload, cfg.ErrorCorrection)
	if err != nil {
		return nil, err
	}

	switch cfg.Format {
	case FormatSVG:
		content, err := renderSVG(matrix, cfg)
		if err != nil {
			return nil, err
		}
		return NewResult([]byte(content), FormatSVG), nil
	case FormatPNG, FormatWEBP, FormatJPEG, FormatBMP:
		raw, err := renderRaster(matrix, cfg, cfg.Format)
		if err != nil {
			return nil, err
		}
		return NewResult(raw, cfg.Format), nil
	case FormatEPS:
		content, err := renderEPS(matrix, cfg)
		if err != nil {
			return nil, err
		}
		return NewResult([]byte(content), FormatEPS), nil
	default:
		return nil, fmt.Errorf("%w %q", ErrInvalidFormat, cfg.Format)
	}
}
