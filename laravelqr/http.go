package laravelqr

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

// Response wraps a generated QR Result into a Laravel *web.Response with
// Content-Type, ETag, Cache-Control, and conditional 304 Not Modified support.
func Response(res *qrcode.Result) *web.Response {
	etag := res.ETag()
	r := (&web.Response{
		Status: http.StatusOK,
		Header: http.Header{},
		Body:   res.Bytes(),
	}).
		WithHeader("Content-Type", res.MimeType()).
		WithHeader("ETag", etag).
		WithHeader("Cache-Control", "private, max-age=86400")

	return r.Then(func(req *web.Request, out *web.Response) error {
		if req != nil && etagMatches(req.Header.Get("If-None-Match"), etag) {
			out.Status = http.StatusNotModified
			out.Body = nil
		}
		return nil
	})
}

// Handler creates a Laravel web.Handler that generates a QR code from payloadFn,
// honoring Laravel cache settings when CacheEnabled is true on gen.
func Handler(gen *qrcode.Generator, payloadFn func(*web.Request) (string, error)) web.Handler {
	if gen == nil {
		gen = qrcode.New()
	}
	return func(r *web.Request) *web.Response {
		payload, err := payloadFn(r)
		if err != nil {
			return web.Fail(err)
		}
		res, err := GenerateCached(r, gen, payload)
		if err != nil {
			return web.Fail(err)
		}
		return Response(res)
	}
}

func etagMatches(ifNoneMatch, etag string) bool {
	if ifNoneMatch == "" {
		return false
	}
	for part := range strings.SplitSeq(ifNoneMatch, ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "*" || candidate == etag || strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}
