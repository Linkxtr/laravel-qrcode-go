package laravelqr

import (
	"context"
	"flag"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

type optionalInt struct {
	set bool
	val int
}

func (o *optionalInt) String() string {
	if !o.set {
		return ""
	}
	return strconv.Itoa(o.val)
}

func (o *optionalInt) Set(raw string) error {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	o.val = v
	o.set = true
	return nil
}

type optionalFloat struct {
	set bool
	val float64
}

func (o *optionalFloat) String() string {
	if !o.set {
		return ""
	}
	return strconv.FormatFloat(o.val, 'g', -1, 64)
}

func (o *optionalFloat) Set(raw string) error {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return err
	}
	o.val = v
	o.set = true
	return nil
}

// GenerateCommand implements the `qrcode:generate` Artisan-style Laravel console command.
type GenerateCommand struct {
	base *qrcode.Generator

	output          string
	format          string
	size            optionalInt
	margin          optionalInt
	errorCorrection string
	style           string
	eye             string
	color           string
	bg              string
	gradientStart   string
	gradientEnd     string
	gradientType    string
	merge           string
	mergePercentage optionalFloat
}

// Command returns a laravel.Command for `qrcode:generate` seeded from gen.
func Command(gen *qrcode.Generator) laravel.Command {
	if gen == nil {
		gen = qrcode.New()
	}
	return &GenerateCommand{base: gen}
}

// RegisterCommands registers `qrcode:generate` on r.
func RegisterCommands(r *laravel.Registrar, gen ...*qrcode.Generator) {
	if r == nil {
		return
	}
	var base *qrcode.Generator
	if len(gen) > 0 {
		base = gen[0]
	}
	r.Commands(Command(base))
}

// Name returns the CLI command name ("qrcode:generate").
func (*GenerateCommand) Name() string { return "qrcode:generate" }

// Description returns the one-line summary shown in Artisan help output.
func (*GenerateCommand) Description() string { return "Generate a QR code from the command line" }

// Arguments declares the required positional PAYLOAD argument.
func (*GenerateCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{
			Name:        "PAYLOAD",
			Description: "Text or URI payload to encode in the QR code",
			Required:    true,
		},
	}
}

// Flags declares all CLI options supported by `qrcode:generate`.
func (g *GenerateCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&g.output, "output", "", "Optional file `path` to save the generated QR code")
	flags.StringVar(&g.format, "format", "", "Output `format` (svg, png, eps, webp, jpeg, bmp)")
	flags.Var(&g.size, "size", "Output pixel `size`")
	flags.Var(&g.margin, "margin", "Quiet-zone `margin` in modules")
	flags.StringVar(&g.errorCorrection, "error-correction", "", "Error correction `level` (L, M, Q, H)")
	flags.StringVar(&g.style, "style", "", "Data module `style` (square, dot, round)")
	flags.StringVar(&g.eye, "eye", "", "Corner eye `style` (square, circle, rounded)")
	flags.StringVar(&g.color, "color", "", "Foreground `color` as hex (#RRGGBB) or CSV (r,g,b[,a])")
	flags.StringVar(&g.bg, "bg", "", "Background `color` as hex (#RRGGBB) or CSV (r,g,b[,a])")
	flags.StringVar(&g.gradientStart, "gradient-start", "", "Gradient start `color` as hex or CSV")
	flags.StringVar(&g.gradientEnd, "gradient-end", "", "Gradient end `color` as hex or CSV")
	flags.StringVar(&g.gradientType, "gradient-type", "", "Gradient `type` (vertical, horizontal, diagonal, inverse_diagonal, radial)")
	flags.StringVar(&g.merge, "merge", "", "Path to a raster logo `image` to merge into the center")
	flags.Var(&g.mergePercentage, "merge-percentage", "Fraction of QR code covered by the logo (0.01..0.50, default 0.2)")
}

// Run executes `qrcode:generate` and writes either to `--output` or stdout.
func (g *GenerateCommand) Run(_ context.Context, c *console.Console) error {
	payload := ""
	if len(c.Args) > 0 {
		payload = c.Args[0]
	}

	builder, err := g.buildGenerator()
	if err != nil {
		return err
	}

	res, err := builder.Generate(payload)
	if err != nil {
		return err
	}

	if g.output != "" {
		if err := res.SaveToFile(g.output); err != nil {
			return err
		}
		c.Successf("QR code saved to %s", g.output)
		return nil
	}

	if text := res.String(); text != "" {
		c.Line(text)
	} else {
		c.Line(res.ToDataURI())
	}
	return nil
}

func (g *GenerateCommand) buildGenerator() (*qrcode.Generator, error) {
	b := g.base
	if b == nil {
		b = qrcode.New()
	}

	var err error
	if b, err = applyCommandBaseFlags(b, g); err != nil {
		return nil, err
	}
	if b, err = applyCommandGradientFlags(b, g); err != nil {
		return nil, err
	}
	if b, err = applyCommandMergeFlags(b, g); err != nil {
		return nil, err
	}
	return b, nil
}

func applyCommandBaseFlags(b *qrcode.Generator, g *GenerateCommand) (*qrcode.Generator, error) {
	if g.format != "" {
		f, err := qrcode.ParseFormat(g.format)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.Format(f)
	}
	if g.size.set {
		b = b.Size(g.size.val)
	}
	if g.margin.set {
		b = b.Margin(g.margin.val)
	}
	if g.errorCorrection != "" {
		ec, err := qrcode.ParseErrorCorrectionLevel(g.errorCorrection)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.ErrorCorrection(ec)
	}
	if g.style != "" {
		st, err := qrcode.ParseStyle(g.style)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.Style(st)
	}
	if g.eye != "" {
		eye, err := qrcode.ParseEyeStyle(g.eye)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.Eye(eye)
	}
	if g.color != "" {
		col, err := qrcode.ParseRGB(g.color)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.Color(col)
	}
	if g.bg != "" {
		bg, err := qrcode.ParseRGB(g.bg)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
		b = b.BackgroundColor(bg)
	}
	return b, nil
}

func applyCommandGradientFlags(b *qrcode.Generator, g *GenerateCommand) (*qrcode.Generator, error) {
	hasStart := g.gradientStart != ""
	hasEnd := g.gradientEnd != ""
	hasType := g.gradientType != ""

	if hasStart != hasEnd {
		return nil, console.Usagef("both `--gradient-start` and `--gradient-end` must be provided together")
	}
	if !hasStart && hasType {
		return nil, console.Usagef("`--gradient-type` requires both `--gradient-start` and `--gradient-end`")
	}
	if !hasStart {
		return b, nil
	}

	start, err := qrcode.ParseRGB(g.gradientStart)
	if err != nil {
		return nil, console.Usagef("%s", err.Error())
	}
	end, err := qrcode.ParseRGB(g.gradientEnd)
	if err != nil {
		return nil, console.Usagef("%s", err.Error())
	}
	gradType := qrcode.GradientVertical
	if hasType {
		gradType, err = qrcode.ParseGradientType(g.gradientType)
		if err != nil {
			return nil, console.Usagef("%s", err.Error())
		}
	}
	return b.Gradient(start, end, gradType), nil
}

func applyCommandMergeFlags(b *qrcode.Generator, g *GenerateCommand) (*qrcode.Generator, error) {
	if g.merge == "" {
		if g.mergePercentage.set {
			return nil, console.Usagef("`--merge-percentage` requires `--merge`")
		}
		return b, nil
	}
	pct := 0.2
	if g.mergePercentage.set {
		pct = g.mergePercentage.val
	}
	return b.Merge(g.merge, pct), nil
}
