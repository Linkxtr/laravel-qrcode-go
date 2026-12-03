package qrcode

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Result holds generated QR code output bytes paired with its output Format.
type Result struct {
	content []byte
	format  Format
}

// NewResult constructs a Result from raw encoded bytes and format.
func NewResult(content []byte, format Format) *Result {
	return &Result{
		content: bytes.Clone(content),
		format:  format,
	}
}

// Bytes returns a copy of the raw encoded output bytes.
func (r *Result) Bytes() []byte {
	return bytes.Clone(r.content)
}

// String returns the UTF-8 output for text-based formats (SVG, EPS), or an empty
// string for binary raster formats (PNG, WebP, JPEG, BMP).
func (r *Result) String() string {
	if r.format == FormatSVG || r.format == FormatEPS {
		return string(r.content)
	}
	return ""
}

// Format returns the output Format of the generated QR code.
func (r *Result) Format() Format { return r.format }

// MimeType returns the HTTP Content-Type MIME type for this QR code.
func (r *Result) MimeType() string { return r.format.MimeType() }

// IsSVG reports whether the output format is FormatSVG.
func (r *Result) IsSVG() bool { return r.format == FormatSVG }

// ToHTML returns an HTML-embeddable snippet. For SVG, any leading <?xml ...?>
// declaration is stripped; for other formats, an <img> data URI tag is returned.
func (r *Result) ToHTML() string {
	if r.IsSVG() {
		return stripXMLProlog(string(r.content))
	}
	return fmt.Sprintf(`<img src="%s" alt="QR Code" />`, r.ToDataURI())
}

// ToTemplateHTML returns ToHTML wrapped as html/template.HTML for safe rendering.
func (r *Result) ToTemplateHTML() template.HTML {
	return template.HTML(r.ToHTML())
}

// ToDataURI encodes the QR code as a data:<mime>;base64,<payload> URI.
func (r *Result) ToDataURI() string {
	encoded := base64.StdEncoding.EncodeToString(r.content)
	return fmt.Sprintf("data:%s;base64,%s", r.MimeType(), encoded)
}

// ETag computes a strong quoted SHA-256 ETag header value for HTTP caching.
func (r *Result) ETag() string {
	sum := sha256.Sum256(r.content)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

// SaveToFile writes the generated QR code bytes to path, failing if the parent
// directory does not exist.
func (r *Result) SaveToFile(path string) error {
	parent := filepath.Dir(path)
	if parent != "" && parent != "." {
		info, err := os.Stat(parent)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("%w %q: target directory does not exist", ErrCannotWriteFile, path)
		}
	}
	if err := os.WriteFile(path, r.content, 0o644); err != nil {
		return fmt.Errorf("%w %q: %v", ErrCannotWriteFile, path, err)
	}
	return nil
}

// ServeHTTP writes the QR code as an HTTP response with Content-Type, ETag,
// Cache-Control, and If-None-Match (304 Not Modified) handling.
func (r *Result) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	etag := r.ETag()
	w.Header().Set("Content-Type", r.MimeType())
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=86400")

	if req != nil && etagMatches(req.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Length", strconv.Itoa(len(r.content)))
	w.WriteHeader(http.StatusOK)
	if req != nil && req.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(r.content)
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

func stripXMLProlog(svg string) string {
	trimmed := strings.TrimLeft(svg, " \t\r\n")
	if rest, ok := strings.CutPrefix(trimmed, "<?xml"); ok {
		if end := strings.Index(rest, "?>"); end >= 0 {
			return strings.TrimLeft(rest[end+2:], " \t\r\n")
		}
	}
	return svg
}
