package qrcode

import (
	"encoding/base64"
	"fmt"
	"math"
	"strings"
)

func renderSVG(matrix *Matrix, cfg Config) (string, error) {
	size := cfg.Size
	totalModules := matrix.Width + 2*cfg.Margin
	scale := float64(size) / float64(totalModules)

	var out strings.Builder
	out.Grow(4096)
	fmt.Fprintf(&out, `<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" version="1.1" width="%d" height="%d" viewBox="0 0 %d %d">`, size, size, size, size)

	bg := cfg.BackgroundColor.ToRGB()
	if bg.A > 0 {
		fmt.Fprintf(&out, `<rect x="0" y="0" width="%d" height="%d" %s/>`, size, size, rgbFillAttr(bg))
	}

	fmt.Fprintf(&out, `<g transform="scale(%.6f)"><g transform="translate(%d,%d)">`, scale, cfg.Margin, cfg.Margin)

	defaultFill := rgbFillAttr(cfg.Color.ToRGB())
	if cfg.Gradient != nil {
		writeSVGGradientDefs(&out, matrix.Width, *cfg.Gradient)
		defaultFill = `fill="url(#qr-grad)"`
	}

	writeSVGEyes(&out, matrix.Width, cfg, defaultFill)
	writeSVGModules(&out, matrix, cfg, defaultFill)
	out.WriteString("</g></g>")

	if cfg.Merge != nil {
		logo, err := InspectMergeLogo(cfg.Merge, size)
		if err != nil {
			return "", err
		}
		encoded := base64.StdEncoding.EncodeToString(cfg.Merge.Data)
		fmt.Fprintf(&out, `<image x="%.4f" y="%.4f" width="%.4f" height="%.4f" href="data:%s;base64,%s"/>`,
			logo.X, logo.Y, logo.TargetWidth, logo.TargetHeight, logo.MimeType, encoded)
	}

	out.WriteString("</svg>")
	return out.String(), nil
}

func rgbFillAttr(rgb RGB) string {
	if rgb.A >= 100 {
		return fmt.Sprintf(`fill="%s"`, rgb.ToHex())
	}
	return fmt.Sprintf(`fill="%s" fill-opacity="%.3f"`, rgb.ToHex(), float64(rgb.A)/100.0)
}

func writeSVGGradientDefs(out *strings.Builder, width int, grad GradientConfig) {
	w := float64(width)
	half := w / 2.0
	out.WriteString("<defs>")
	switch grad.GradientType {
	case GradientVertical:
		fmt.Fprintf(out, `<linearGradient id="qr-grad" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="%g">`, w)
		writeSVGGradientStops(out, grad.Start, grad.End)
		out.WriteString("</linearGradient>")
	case GradientHorizontal:
		fmt.Fprintf(out, `<linearGradient id="qr-grad" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="%g" y2="0">`, w)
		writeSVGGradientStops(out, grad.Start, grad.End)
		out.WriteString("</linearGradient>")
	case GradientDiagonal:
		fmt.Fprintf(out, `<linearGradient id="qr-grad" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="%g" y2="%g">`, w, w)
		writeSVGGradientStops(out, grad.Start, grad.End)
		out.WriteString("</linearGradient>")
	case GradientInverseDiagonal:
		fmt.Fprintf(out, `<linearGradient id="qr-grad" gradientUnits="userSpaceOnUse" x1="0" y1="%g" x2="%g" y2="0">`, w, w)
		writeSVGGradientStops(out, grad.Start, grad.End)
		out.WriteString("</linearGradient>")
	case GradientRadial:
		fmt.Fprintf(out, `<radialGradient id="qr-grad" gradientUnits="userSpaceOnUse" cx="%g" cy="%g" r="%g">`, half, half, half)
		writeSVGGradientStops(out, grad.Start, grad.End)
		out.WriteString("</radialGradient>")
	}
	out.WriteString("</defs>")
}

func writeSVGGradientStops(out *strings.Builder, start, end RGB) {
	writeSVGStop(out, "0%", start)
	writeSVGStop(out, "100%", end)
}

func writeSVGStop(out *strings.Builder, offset string, rgb RGB) {
	if rgb.A >= 100 {
		fmt.Fprintf(out, `<stop offset="%s" stop-color="%s"/>`, offset, rgb.ToHex())
		return
	}
	fmt.Fprintf(out, `<stop offset="%s" stop-color="%s" stop-opacity="%.3f"/>`, offset, rgb.ToHex(), float64(rgb.A)/100.0)
}

func writeSVGEyes(out *strings.Builder, width int, cfg Config, defaultFill string) {
	positions := [3][3]int{
		{0, 0, 0},
		{0, width - 7, 1},
		{width - 7, 0, 2},
	}
	outerStyle := cfg.EyeStyle
	innerStyle := outerStyle
	if cfg.InternalEyeStyle != nil {
		innerStyle = *cfg.InternalEyeStyle
	}

	for _, pos := range positions {
		ox, oy, idx := float64(pos[0]), float64(pos[1]), pos[2]
		outerFill, innerFill := defaultFill, defaultFill
		if ec := cfg.EyeColors[idx]; ec != nil {
			outerFill = rgbFillAttr(ec.Outer)
			if ec.Inner != nil {
				innerFill = rgbFillAttr(*ec.Inner)
			} else {
				innerFill = outerFill
			}
		}
		writeSVGEyeOuter(out, ox, oy, outerStyle, outerFill)
		writeSVGEyeInner(out, ox, oy, innerStyle, innerFill)
	}
}

func writeSVGEyeOuter(out *strings.Builder, ox, oy float64, style EyeStyle, fillAttr string) {
	switch style {
	case EyeSquare:
		fmt.Fprintf(out, `<path fill-rule="evenodd" d="M%g %gh7v7h-7z M%g %gv5h5v-5z" %s/>`, ox, oy, ox+1, oy+1, fillAttr)
	case EyeCircle:
		cx, cy := ox+3.5, oy+3.5
		fmt.Fprintf(out, `<path fill-rule="evenodd" d="%s%s" %s/>`, svgCirclePath(cx, cy, 3.5), svgCirclePath(cx, cy, 2.5), fillAttr)
	case EyeRounded:
		fmt.Fprintf(out, `<path fill-rule="evenodd" d="%s%s" %s/>`, svgRoundedRectPath(ox, oy, 7, 1.75), svgRoundedRectPath(ox+1, oy+1, 5, 1.1), fillAttr)
	}
}

func writeSVGEyeInner(out *strings.Builder, ox, oy float64, style EyeStyle, fillAttr string) {
	switch style {
	case EyeSquare:
		fmt.Fprintf(out, `<rect x="%g" y="%g" width="3" height="3" %s/>`, ox+2, oy+2, fillAttr)
	case EyeCircle:
		fmt.Fprintf(out, `<circle cx="%g" cy="%g" r="1.5" %s/>`, ox+3.5, oy+3.5, fillAttr)
	case EyeRounded:
		fmt.Fprintf(out, `<rect x="%g" y="%g" width="3" height="3" rx="0.85" ry="0.85" %s/>`, ox+2, oy+2, fillAttr)
	}
}

func svgCirclePath(cx, cy, r float64) string {
	return fmt.Sprintf("M%g %ga%g %g 0 1 0 %g 0a%g %g 0 1 0 %g 0Z", cx-r, cy, r, r, 2*r, r, r, -2*r)
}

func svgRoundedRectPath(x, y, size, r float64) string {
	straight := size - 2*r
	return fmt.Sprintf("M%g %gh%ga%g %g 0 0 1 %g %gv%ga%g %g 0 0 1 -%g %gh-%ga%g %g 0 0 1 -%g -%gv-%ga%g %g 0 0 1 %g -%gZ",
		x+r, y, straight, r, r, r, r, straight, r, r, r, r, straight, r, r, r, r, straight, r, r, r, r)
}

func writeSVGModules(out *strings.Builder, matrix *Matrix, cfg Config, fillAttr string) {
	switch cfg.Style {
	case StyleSquare:
		var pathData strings.Builder
		for y := 0; y < matrix.Width; y++ {
			for x := 0; x < matrix.Width; x++ {
				if !matrix.IsFinder(x, y) && matrix.IsDark(x, y) {
					fmt.Fprintf(&pathData, "M%d %dh1v1h-1z", x, y)
				}
			}
		}
		fmt.Fprintf(out, `<path d="%s" %s/>`, pathData.String(), fillAttr)
	case StyleDot:
		r := clampFloat(cfg.StyleSize*0.5, 0.15, 0.5)
		fmt.Fprintf(out, "<g %s>", fillAttr)
		for y := 0; y < matrix.Width; y++ {
			for x := 0; x < matrix.Width; x++ {
				if !matrix.IsFinder(x, y) && matrix.IsDark(x, y) {
					fmt.Fprintf(out, `<circle cx="%g" cy="%g" r="%.3f"/>`, float64(x)+0.5, float64(y)+0.5, r)
				}
			}
		}
		out.WriteString("</g>")
	case StyleRound:
		rx := clampFloat(cfg.StyleSize*0.5, 0.05, 0.5)
		fmt.Fprintf(out, "<g %s>", fillAttr)
		for y := 0; y < matrix.Width; y++ {
			for x := 0; x < matrix.Width; x++ {
				if !matrix.IsFinder(x, y) && matrix.IsDark(x, y) {
					fmt.Fprintf(out, `<rect x="%d" y="%d" width="1" height="1" rx="%.3f" ry="%.3f"/>`, x, y, rx, rx)
				}
			}
		}
		out.WriteString("</g>")
	}
}

func clampFloat(v, minVal, maxVal float64) float64 {
	return math.Max(minVal, math.Min(maxVal, v))
}
