package laravelqr

import (
	"errors"
	"fmt"
	"html/template"
	"strconv"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

// ToTemplateHTML converts a QR Result into html/template.HTML for inline template output.
func ToTemplateHTML(res *qrcode.Result) template.HTML {
	if res == nil {
		return ""
	}
	return res.ToTemplateHTML()
}

// TemplateFuncs returns an html/template.FuncMap exposing `qrcode(payload, opts...)`.
// Options may be passed either as alternating key/value arguments (e.g.
// `{{qrcode .URL "size" 240 "color" "#1e40af"}}`) or as a single map[string]any.
func TemplateFuncs(gen *qrcode.Generator) template.FuncMap {
	base := gen
	if base == nil {
		base = qrcode.New()
	}
	return template.FuncMap{
		"qrcode": func(payload string, opts ...any) (template.HTML, error) {
			return renderTemplateQRCode(base, payload, opts...)
		},
	}
}

func renderTemplateQRCode(base *qrcode.Generator, payload string, opts ...any) (template.HTML, error) {
	optMap, err := parseTemplateOpts(opts...)
	if err != nil {
		return "", err
	}
	b, err := applyTemplateOptions(base, optMap)
	if err != nil {
		return "", err
	}
	res, err := b.Generate(payload)
	if err != nil {
		return "", err
	}
	return res.ToTemplateHTML(), nil
}

func parseTemplateOpts(opts ...any) (map[string]any, error) {
	out := make(map[string]any)
	if len(opts) == 0 {
		return out, nil
	}
	if len(opts) == 1 {
		switch m := opts[0].(type) {
		case map[string]any:
			return m, nil
		case map[string]string:
			for k, v := range m {
				out[k] = v
			}
			return out, nil
		default:
			return nil, errors.New("qrcode template helper expects key-value pairs or a map of options")
		}
	}
	if len(opts)%2 != 0 {
		return nil, errors.New("qrcode template helper options must be key-value pairs")
	}
	for i := 0; i < len(opts); i += 2 {
		key, ok := opts[i].(string)
		if !ok {
			return nil, fmt.Errorf("qrcode template option key must be string, got %T", opts[i])
		}
		out[key] = opts[i+1]
	}
	return out, nil
}

func applyTemplateOptions(b *qrcode.Generator, opts map[string]any) (*qrcode.Generator, error) {
	var err error
	if v, ok := opts["size"]; ok {
		sz, convErr := toInt(v)
		if convErr != nil {
			return nil, fmt.Errorf("invalid size option: %w", convErr)
		}
		b = b.Size(sz)
	}
	if v, ok := opts["margin"]; ok {
		m, convErr := toInt(v)
		if convErr != nil {
			return nil, fmt.Errorf("invalid margin option: %w", convErr)
		}
		b = b.Margin(m)
	}
	if v, ok := opts["format"]; ok {
		f, parseErr := qrcode.ParseFormat(fmt.Sprint(v))
		if parseErr != nil {
			return nil, parseErr
		}
		b = b.Format(f)
	}
	if v, ok := opts["error_correction"]; ok {
		ec, parseErr := qrcode.ParseErrorCorrectionLevel(fmt.Sprint(v))
		if parseErr != nil {
			return nil, parseErr
		}
		b = b.ErrorCorrection(ec)
	}
	if b, err = applyTemplateStyleOptions(b, opts); err != nil {
		return nil, err
	}
	return applyTemplateGradientOptions(b, opts)
}

func applyTemplateStyleOptions(b *qrcode.Generator, opts map[string]any) (*qrcode.Generator, error) {
	var hasStyleSize bool
	var styleSize float64
	if v, ok := opts["style_size"]; ok {
		f, err := toFloat64(v)
		if err != nil {
			return nil, fmt.Errorf("invalid style_size option: %w", err)
		}
		hasStyleSize = true
		styleSize = f
	}
	if v, ok := opts["style"]; ok {
		st, err := qrcode.ParseStyle(fmt.Sprint(v))
		if err != nil {
			return nil, err
		}
		if hasStyleSize {
			b = b.Style(st, styleSize)
		} else {
			b = b.Style(st)
		}
	} else if hasStyleSize {
		b = b.Style(b.Config().Style, styleSize)
	}

	if v, ok := opts["eye"]; ok {
		eye, err := qrcode.ParseEyeStyle(fmt.Sprint(v))
		if err != nil {
			return nil, err
		}
		b = b.Eye(eye)
	}
	if v, ok := opts["internal_eye"]; ok {
		eye, err := qrcode.ParseEyeStyle(fmt.Sprint(v))
		if err != nil {
			return nil, err
		}
		b = b.InternalEye(eye)
	}
	if v, ok := opts["color"]; ok {
		col, err := toColorValue(v)
		if err != nil {
			return nil, err
		}
		b = b.Color(col)
	}
	if v, ok := opts["bg"]; ok {
		col, err := toColorValue(v)
		if err != nil {
			return nil, err
		}
		b = b.BackgroundColor(col)
	} else if v, ok := opts["background_color"]; ok {
		col, err := toColorValue(v)
		if err != nil {
			return nil, err
		}
		b = b.BackgroundColor(col)
	}
	return b, nil
}

func applyTemplateGradientOptions(b *qrcode.Generator, opts map[string]any) (*qrcode.Generator, error) {
	startVal, hasStart := opts["gradient_start"]
	endVal, hasEnd := opts["gradient_end"]
	typeVal, hasType := opts["gradient_type"]

	if hasStart != hasEnd {
		return nil, errors.New("both `gradient_start` and `gradient_end` must be provided together")
	}
	if !hasStart && hasType {
		return nil, errors.New("`gradient_type` requires both `gradient_start` and `gradient_end`")
	}
	if !hasStart {
		return b, nil
	}

	start, err := qrcode.ParseRGB(fmt.Sprint(startVal))
	if err != nil {
		return nil, err
	}
	end, err := qrcode.ParseRGB(fmt.Sprint(endVal))
	if err != nil {
		return nil, err
	}
	gradType := qrcode.GradientVertical
	if hasType {
		gradType, err = qrcode.ParseGradientType(fmt.Sprint(typeVal))
		if err != nil {
			return nil, err
		}
	}
	return b.Gradient(start, end, gradType), nil
}

func toInt(v any) (int, error) {
	switch n := v.(type) {
	case int:
		return n, nil
	case int64:
		return int(n), nil
	case uint:
		return int(n), nil
	case string:
		return strconv.Atoi(n)
	default:
		return strconv.Atoi(fmt.Sprint(v))
	}
}

func toFloat64(v any) (float64, error) {
	switch f := v.(type) {
	case float64:
		return f, nil
	case float32:
		return float64(f), nil
	case int:
		return float64(f), nil
	case string:
		return strconv.ParseFloat(f, 64)
	default:
		return strconv.ParseFloat(fmt.Sprint(v), 64)
	}
}

func toColorValue(v any) (qrcode.ColorValue, error) {
	switch c := v.(type) {
	case qrcode.ColorValue:
		return c, nil
	case string:
		return qrcode.ParseRGB(c)
	default:
		return qrcode.ParseRGB(fmt.Sprint(v))
	}
}
