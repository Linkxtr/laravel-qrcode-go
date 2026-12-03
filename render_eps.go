package qrcode

import (
	"encoding/hex"
	"fmt"
	"image"
	"math"
	"strings"

	"golang.org/x/image/draw"
)

func renderEPS(matrix *Matrix, cfg Config) (string, error) {
	size := cfg.Size
	totalModules := matrix.Width + 2*cfg.Margin
	scale := float64(size) / float64(totalModules)
	margin := float64(cfg.Margin)

	var out strings.Builder
	out.Grow(4096)
	fmt.Fprintf(&out, "%%!PS-Adobe-3.0 EPSF-3.0\n")
	fmt.Fprintf(&out, "%%%%BoundingBox: 0 0 %d %d\n", size, size)
	fmt.Fprintf(&out, "%%%%Creator: linkxtr-qrcode-go\n")
	fmt.Fprintf(&out, "%%%%EndComments\n")

	writeEPSColor(&out, cfg.BackgroundColor, cfg.ColorModel)
	fmt.Fprintf(&out, "0 0 %d %d rectfill\n", size, size)

	writeEPSColor(&out, cfg.Color, cfg.ColorModel)
	for y := 0; y < matrix.Width; y++ {
		for x := 0; x < matrix.Width; x++ {
			if !matrix.IsDark(x, y) || matrix.IsFinder(x, y) {
				continue
			}
			px := (margin + float64(x)) * scale
			py := float64(size) - (margin+float64(y)+1.0)*scale
			fmt.Fprintf(&out, "%.3f %.3f %.3f %.3f rectfill\n", px, py, scale, scale)
		}
	}

	writeEPSEyes(&out, matrix, cfg, scale, margin)

	if cfg.Merge != nil {
		if err := writeEPSLogo(&out, cfg.Merge, size); err != nil {
			return "", err
		}
	}

	out.WriteString("showpage\n%%EOF\n")
	return out.String(), nil
}

func writeEPSEyes(out *strings.Builder, matrix *Matrix, cfg Config, scale, margin float64) {
	w := matrix.Width
	eyes := [3][3]int{{0, 0, 0}, {0, w - 7, 1}, {w - 7, 0, 2}}

	for _, eye := range eyes {
		ox, oy, idx := eye[0], eye[1], eye[2]
		outerCol, innerCol := cfg.Color, cfg.Color
		if ec := cfg.EyeColors[idx]; ec != nil {
			outerCol = ec.Outer
			if ec.Inner != nil {
				innerCol = *ec.Inner
			} else {
				innerCol = ec.Outer
			}
		}

		for dy := 0; dy < 7; dy++ {
			for dx := 0; dx < 7; dx++ {
				x, y := ox+dx, oy+dy
				if !matrix.IsDark(x, y) {
					continue
				}
				if dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4 {
					writeEPSColor(out, innerCol, cfg.ColorModel)
				} else {
					writeEPSColor(out, outerCol, cfg.ColorModel)
				}
				px := (margin + float64(x)) * scale
				py := float64(cfg.Size) - (margin+float64(y)+1.0)*scale
				fmt.Fprintf(out, "%.3f %.3f %.3f %.3f rectfill\n", px, py, scale, scale)
			}
		}
	}
}

func writeEPSColor(out *strings.Builder, color ColorValue, model ColorModel) {
	switch model {
	case ColorModelCMYK:
		c := color.ToCMYK()
		fmt.Fprintf(out, "%.4f %.4f %.4f %.4f setcmykcolor\n",
			float64(c.C)/100.0, float64(c.M)/100.0, float64(c.Y)/100.0, float64(c.K)/100.0)
	case ColorModelGray:
		g := color.ToGray()
		fmt.Fprintf(out, "%.4f setgray\n", float64(g.Value)/100.0)
	default:
		rgb := color.ToRGB()
		fmt.Fprintf(out, "%.4f %.4f %.4f setrgbcolor\n",
			float64(rgb.R)/255.0, float64(rgb.G)/255.0, float64(rgb.B)/255.0)
	}
}

func writeEPSLogo(out *strings.Builder, merge *MergeConfig, canvasSize int) error {
	logo, err := InspectMergeLogo(merge, canvasSize)
	if err != nil {
		return err
	}
	w := max(1, int(math.Round(logo.TargetWidth)))
	h := max(1, int(math.Round(logo.TargetHeight)))
	posX := int(math.Round(float64(canvasSize-w) / 2.0))
	posY := int(math.Round(float64(canvasSize-h) / 2.0))

	resized := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(resized, resized.Bounds(), logo.Image, logo.Image.Bounds(), draw.Src, nil)

	rgbBytes := make([]byte, w*h*3)
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			c := resized.NRGBAAt(px, py)
			a := float64(c.A) / 255.0
			inv := 1.0 - a
			idx := (py*w + px) * 3
			rgbBytes[idx] = uint8(math.Round(float64(c.R)*a + 255.0*inv))
			rgbBytes[idx+1] = uint8(math.Round(float64(c.G)*a + 255.0*inv))
			rgbBytes[idx+2] = uint8(math.Round(float64(c.B)*a + 255.0*inv))
		}
	}
	hexStr := hex.EncodeToString(rgbBytes)

	fmt.Fprintf(out, "gsave\n")
	fmt.Fprintf(out, "%d %d translate\n", posX, posY)
	fmt.Fprintf(out, "%d %d scale\n", w, h)
	fmt.Fprintf(out, "%d %d 8 [%d 0 0 -%d 0 %d]\n", w, h, w, h, h)
	fmt.Fprintf(out, "{currentfile %d string readhexstring pop} false 3 colorimage\n", w*3)
	for i := 0; i < len(hexStr); i += 72 {
		end := min(len(hexStr), i+72)
		out.WriteString(hexStr[i:end])
		out.WriteByte('\n')
	}
	out.WriteString("grestore\n")
	return nil
}
