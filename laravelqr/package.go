package laravelqr

import (
	"context"
	"html/template"

	laravel "go.laravel.com"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

type qrPackage struct {
	base *qrcode.Generator
}

// Package returns a laravel.Package that loads QRCODE_* env config (unless a
// preconfigured *qrcode.Generator is supplied), registers the Generator service,
// adds the `qrcode:generate` command, and registers the `qrcode` view helper.
func Package(gen ...*qrcode.Generator) laravel.Package {
	var base *qrcode.Generator
	if len(gen) > 0 {
		base = gen[0]
	}
	return &qrPackage{base: base}
}

// Register installs the QR code generator service, console command, and view helper.
func (p *qrPackage) Register(app *laravel.Registrar) error {
	gen := p.base
	if gen == nil {
		var err error
		gen, err = NewFromEnv(app.Env())
		if err != nil {
			return err
		}
	}

	app.Services(gen)
	RegisterCommands(app, gen)
	app.ViewFuncs(func(_ context.Context) template.FuncMap {
		return TemplateFuncs(gen)
	})
	return nil
}

// From retrieves the *qrcode.Generator registered on ctx's Laravel application.
func From(ctx context.Context) *qrcode.Generator {
	return laravel.ServicesOf[*qrcode.Generator](ctx)
}
