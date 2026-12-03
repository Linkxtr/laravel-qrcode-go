package qrcode

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
)

func renderRaster(matrix *Matrix, cfg Config, format Format) ([]byte, error) {
	size := cfg.Size
	canvas := image.NewNRGBA(image.Rect(0, 0, size, size))
	fillBackground(canvas, cfg.BackgroundColor.ToRGB())

	totalModules := matrix.Width + 2*cfg.Margin
	scale := float64(size) / float64(totalModules)
	marginPx := float64(cfg.Margin) * scale

	drawRasterModules(canvas, matrix, cfg, scale, marginPx)
	drawRasterEyes(canvas, matrix.Width, cfg, scale, marginPx)

	if cfg.Merge != nil {
		if err := compositeMergeLogo(canvas, cfg.Merge, size); err != nil {
			return nil, err
		}
	}

	return encodeRasterImage(canvas, format)
}

func fillBackground(img *image.NRGBA, bg RGB) {
	col := rgbToNRGBA(bg)
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.SetNRGBA(x, y, col)
		}
	}
}

func drawRasterModules(img *image.NRGBA, matrix *Matrix, cfg Config, scale, marginPx float64) {
	dotR := clampFloat(cfg.StyleSize*0.5, 0.15, 0.5) * scale
	roundR := clampFloat(cfg.StyleSize*0.5, 0.05, 0.5) * scale
	half := scale * 0.5

	for my := 0; my < matrix.Width; my++ {
		for mx := 0; mx < matrix.Width; mx++ {
			if matrix.IsFinder(mx, my) || !matrix.IsDark(mx, my) {
				continue
			}
			cx := marginPx + (float64(mx)+0.5)*scale
			cy := marginPx + (float64(my)+0.5)*scale
			paintShape(img, cx, cy, half, half, func(dx, dy float64) float64 {
				switch cfg.Style {
				case StyleDot:
					return math.Hypot(dx, dy) - dotR
				case StyleRound:
					return sdfRoundedBox(dx, dy, half, half, roundR)
				default:
					return sdfBox(dx, dy, half, half)
				}
			}, func(px, py float64) RGB {
				return foregroundColorAt(cfg, matrix.Width, scale, marginPx, px, py)
			})
		}
	}
}

func drawRasterEyes(img *image.NRGBA, width int, cfg Config, scale, marginPx float64) {
	positions := [3][3]int{{0, 0, 0}, {0, width - 7, 1}, {width - 7, 0, 2}}
	outerStyle := cfg.EyeStyle
	innerStyle := outerStyle
	if cfg.InternalEyeStyle != nil {
		innerStyle = *cfg.InternalEyeStyle
	}

	for _, pos := range positions {
		ox, oy, idx := float64(pos[0]), float64(pos[1]), pos[2]
		ec := cfg.EyeColors[idx]
		cx := marginPx + (ox+3.5)*scale
		cy := marginPx + (oy+3.5)*scale

		// Outer 7x7 ring
		paintShape(img, cx, cy, 3.5*scale, 3.5*scale, func(dx, dy float64) float64 {
			return sdfEyeOuter(dx, dy, scale, outerStyle)
		}, func(px, py float64) RGB {
			if ec != nil {
				return ec.Outer
			}
			return foregroundColorAt(cfg, width, scale, marginPx, px, py)
		})

		// Inner 3x3 core
		paintShape(img, cx, cy, 1.5*scale, 1.5*scale, func(dx, dy float64) float64 {
			return sdfEyeInner(dx, dy, scale, innerStyle)
		}, func(px, py float64) RGB {
			if ec != nil {
				if ec.Inner != nil {
					return *ec.Inner
				}
				return ec.Outer
			}
			return foregroundColorAt(cfg, width, scale, marginPx, px, py)
		})
	}
}

func sdfEyeOuter(dx, dy, scale float64, style EyeStyle) float64 {
	switch style {
	case EyeCircle:
		outer := math.Hypot(dx, dy) - 3.5*scale
		inner := math.Hypot(dx, dy) - 2.5*scale
		return math.Max(outer, -inner)
	case EyeRounded:
		outer := sdfRoundedBox(dx, dy, 3.5*scale, 3.5*scale, 1.75*scale)
		inner := sdfRoundedBox(dx, dy, 2.5*scale, 2.5*scale, 1.1*scale)
		return math.Max(outer, -inner)
	default:
		outer := sdfBox(dx, dy, 3.5*scale, 3.5*scale)
		inner := sdfBox(dx, dy, 2.5*scale, 2.5*scale)
		return math.Max(outer, -inner)
	}
}

func sdfEyeInner(dx, dy, scale float64, style EyeStyle) float64 {
	switch style {
	case EyeCircle:
		return math.Hypot(dx, dy) - 1.5*scale
	case EyeRounded:
		return sdfRoundedBox(dx, dy, 1.5*scale, 1.5*scale, 0.85*scale)
	default:
		return sdfBox(dx, dy, 1.5*scale, 1.5*scale)
	}
}

func paintShape(
	img *image.NRGBA,
	cx, cy, halfW, halfH float64,
	sdf func(dx, dy float64) float64,
	colorAt func(px, py float64) RGB,
) {
	b := img.Bounds()
	minX := max(b.Min.X, int(math.Floor(cx-halfW-1.0)))
	maxX := min(b.Max.X-1, int(math.Ceil(cx+halfW+1.0)))
	minY := max(b.Min.Y, int(math.Floor(cy-halfH-1.0)))
	maxY := min(b.Max.Y-1, int(math.Ceil(cy+halfH+1.0)))

	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			dist := sdf(fx-cx, fy-cy)
			coverage := clampFloat(0.5-dist, 0.0, 1.0)
			if coverage <= 0.0 {
				continue
			}
			src := colorAt(fx, fy)
			blendNRGBAPixel(img, px, py, src, coverage)
		}
	}
}

func sdfBox(dx, dy, hw, hh float64) float64 {
	qx := math.Abs(dx) - hw
	qy := math.Abs(dy) - hh
	outDist := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inDist := math.Min(math.Max(qx, qy), 0)
	return outDist + inDist
}

func sdfRoundedBox(dx, dy, hw, hh, r float64) float64 {
	r = math.Min(r, math.Min(hw, hh))
	return sdfBox(dx, dy, hw-r, hh-r) - r
}

func foregroundColorAt(cfg Config, matrixWidth int, scale, marginPx, px, py float64) RGB {
	if cfg.Gradient == nil {
		return cfg.Color.ToRGB()
	}
	grad := *cfg.Gradient
	matPx := float64(matrixWidth) * scale
	u := clampFloat((px-marginPx)/matPx, 0.0, 1.0)
	v := clampFloat((py-marginPx)/matPx, 0.0, 1.0)

	var t float64
	switch grad.GradientType {
	case GradientHorizontal:
		t = u
	case GradientDiagonal:
		t = (u + v) * 0.5
	case GradientInverseDiagonal:
		t = (u + (1.0 - v)) * 0.5
	case GradientRadial:
		t = clampFloat(math.Hypot(u-0.5, v-0.5)/0.5, 0.0, 1.0)
	default:
		t = v
	}

	return RGB{
		R: lerpUint8(grad.Start.R, grad.End.R, t),
		G: lerpUint8(grad.Start.G, grad.End.G, t),
		B: lerpUint8(grad.Start.B, grad.End.B, t),
		A: lerpUint8(grad.Start.A, grad.End.A, t),
	}
}

func lerpUint8(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a)*(1.0-t) + float64(b)*t))
}

func rgbToNRGBA(rgb RGB) color.NRGBA {
	alpha := uint8(math.Round(clampFloat(float64(rgb.A)/100.0, 0.0, 1.0) * 255.0))
	return color.NRGBA{R: rgb.R, G: rgb.G, B: rgb.B, A: alpha}
}

func blendNRGBAPixel(img *image.NRGBA, x, y int, src RGB, coverage float64) {
	srcA := clampFloat(float64(src.A)/100.0, 0.0, 1.0) * coverage
	if srcA <= 0 {
		return
	}
	dst := img.NRGBAAt(x, y)
	dstA := float64(dst.A) / 255.0
	outA := srcA + dstA*(1.0-srcA)
	if outA <= 0 {
		return
	}

	r := (float64(src.R)*srcA + float64(dst.R)*dstA*(1.0-srcA)) / outA
	g := (float64(src.G)*srcA + float64(dst.G)*dstA*(1.0-srcA)) / outA
	b := (float64(src.B)*srcA + float64(dst.B)*dstA*(1.0-srcA)) / outA
	img.SetNRGBA(x, y, color.NRGBA{
		R: uint8(math.Round(clampFloat(r, 0, 255))),
		G: uint8(math.Round(clampFloat(g, 0, 255))),
		B: uint8(math.Round(clampFloat(b, 0, 255))),
		A: uint8(math.Round(clampFloat(outA*255.0, 0, 255))),
	})
}

func compositeMergeLogo(canvas *image.NRGBA, merge *MergeConfig, size int) error {
	logo, err := InspectMergeLogo(merge, size)
	if err != nil {
		return err
	}
	tw := max(1, int(math.Round(logo.TargetWidth)))
	th := max(1, int(math.Round(logo.TargetHeight)))
	ox := int(math.Round(float64(size-tw) / 2.0))
	oy := int(math.Round(float64(size-th) / 2.0))

	scaled := image.NewNRGBA(image.Rect(0, 0, tw, th))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), logo.Image, logo.Image.Bounds(), draw.Src, nil)
	draw.Draw(canvas, image.Rect(ox, oy, ox+tw, oy+th), scaled, image.Point{}, draw.Over)
	return nil
}

func encodeRasterImage(img *image.NRGBA, format Format) ([]byte, error) {
	var buf bytes.Buffer
	switch format {
	case FormatPNG:
		if err := png.Encode(&buf, img); err != nil {
			return nil, fmt.Errorf("%w: png encode: %v", ErrRenderFailed, err)
		}
	case FormatWEBP:
		if err := nativewebp.Encode(&buf, img, nil); err != nil {
			return nil, fmt.Errorf("%w: webp encode: %v", ErrRenderFailed, err)
		}
	case FormatJPEG:
		opaque := flattenOverWhite(img)
		if err := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: 92}); err != nil {
			return nil, fmt.Errorf("%w: jpeg encode: %v", ErrRenderFailed, err)
		}
	case FormatBMP:
		opaque := flattenOverWhite(img)
		if err := bmp.Encode(&buf, opaque); err != nil {
			return nil, fmt.Errorf("%w: bmp encode: %v", ErrRenderFailed, err)
		}
	default:
		return nil, fmt.Errorf("%w: %q is not a raster format", ErrRenderFailed, format)
	}
	return buf.Bytes(), nil
}

func flattenOverWhite(img *image.NRGBA) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			a := uint16(c.A)
			inv := 255 - a
			out.SetRGBA(x, y, color.RGBA{
				R: uint8((uint16(c.R)*a + 255*inv) / 255),
				G: uint8((uint16(c.G)*a + 255*inv) / 255),
				B: uint8((uint16(c.B)*a + 255*inv) / 255),
				A: 255,
			})
		}
	}
	return out
}
