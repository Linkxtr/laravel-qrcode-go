package qrcode

import (
	"errors"
	"fmt"
	"strings"
)

// DataType represents a structured QR code payload generator.
type DataType interface {
	Payload() (string, error)
}

// DataTypeFunc adapts a function into a DataType.
type DataTypeFunc func() (string, error)

// Payload invokes f and returns its generated QR payload string.
func (f DataTypeFunc) Payload() (string, error) {
	if f == nil {
		return "", errors.New("qrcode: nil DataTypeFunc")
	}
	return f()
}

// encodeQueryParams encodes key-value pairs using RFC 3986 percent-encoding (%20 for spaces).
func encodeQueryParams(params [][2]string) string {
	parts := make([]string, 0, len(params))
	for _, p := range params {
		parts = append(parts, encodeRFC3986(p[0])+"="+encodeRFC3986(p[1]))
	}
	return strings.Join(parts, "&")
}

func encodeRFC3986(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	const upperHex = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUnreservedRFC3986(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperHex[c>>4])
		b.WriteByte(upperHex[c&0x0F])
	}
	return b.String()
}

func isUnreservedRFC3986(c byte) bool {
	return (c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

func isValidEmail(address string) bool {
	if address == "" || len(address) > 320 {
		return false
	}
	for i := 0; i < len(address); i++ {
		if address[i] <= ' ' || address[i] == 127 {
			return false
		}
	}
	local, domain, ok := strings.Cut(address, "@")
	if !ok || local == "" || len(local) > 64 || domain == "" || strings.Contains(domain, "@") {
		return false
	}
	if strings.HasPrefix(local, ".") || strings.HasSuffix(local, ".") || strings.Contains(local, "..") {
		return false
	}
	dotIdx := strings.LastIndex(domain, ".")
	if dotIdx < 0 {
		return false
	}
	tld := domain[dotIdx+1:]
	if len(tld) < 2 || !isAlphaNumASCII(tld) {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

func isAlphaNumASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func validatePhoneNumber(raw, dataType string) (string, error) {
	if raw == "" {
		return "", wrapDataTypeErr(dataType, "phone number cannot be empty")
	}
	var cleaned strings.Builder
	for i, r := range raw {
		switch {
		case r == '+' && i == 0:
			cleaned.WriteRune(r)
		case r >= '0' && r <= '9':
			cleaned.WriteRune(r)
		case r == ' ' || r == '(' || r == ')' || r == '.' || r == '-':
			// allowed formatting punctuation
		default:
			return "", wrapDataTypeErr(dataType, fmt.Sprintf("invalid phone number format: %q", raw))
		}
	}
	res := cleaned.String()
	digits := strings.TrimPrefix(res, "+")
	if len(digits) == 0 || len(digits) > 15 {
		return "", wrapDataTypeErr(dataType, fmt.Sprintf("phone number must contain 1 to 15 digits: %q", raw))
	}
	return res, nil
}

// WiFi builds a Wi-Fi network credentials QR payload (WIFI:S:...;T:...;;).
type WiFi struct {
	ssid       string
	encryption string
	hasEnc     bool
	password   string
	hidden     bool
	err        error
}

// NewWiFi creates a WiFi payload builder with the given SSID.
func NewWiFi(ssid string) *WiFi {
	w := &WiFi{ssid: ssid}
	if ssid == "" {
		w.err = wrapDataTypeErr("WiFi", "WiFi SSID must be a non-empty string")
	}
	return w
}

func (w *WiFi) clone() *WiFi {
	cp := *w
	return &cp
}

// Encryption sets the security protocol (WEP, WPA, WPA2, WPA3, or NOPASS).
func (w *WiFi) Encryption(enc string) *WiFi {
	next := w.clone()
	if next.err != nil {
		return next
	}
	trimmed := strings.TrimSpace(enc)
	if trimmed == "" {
		next.encryption = ""
		next.hasEnc = false
		return next
	}
	upper := strings.ToUpper(trimmed)
	switch upper {
	case "WPA2", "WPA3", "WPA":
		upper = "WPA"
	case "WEP", "NOPASS":
	default:
		next.err = wrapDataTypeErr("WiFi", fmt.Sprintf("WiFi encryption must be WEP, WPA, WPA2, WPA3 or NOPASS. Got: %s", upper))
		return next
	}
	if upper == "NOPASS" && next.password != "" {
		next.err = wrapDataTypeErr("WiFi", "WiFi password cannot be provided when encryption is NOPASS")
		return next
	}
	next.encryption = upper
	next.hasEnc = true
	return next
}

// Password sets the Wi-Fi network passphrase.
func (w *WiFi) Password(password string) *WiFi {
	next := w.clone()
	if next.err != nil {
		return next
	}
	if next.hasEnc && next.encryption == "NOPASS" && password != "" {
		next.err = wrapDataTypeErr("WiFi", "WiFi password cannot be provided when encryption is NOPASS")
		return next
	}
	next.password = password
	return next
}

// Hidden marks whether the Wi-Fi SSID is hidden.
func (w *WiFi) Hidden(hidden bool) *WiFi {
	next := w.clone()
	next.hidden = hidden
	return next
}

// Payload encodes the Wi-Fi payload string or returns a validation error.
func (w *WiFi) Payload() (string, error) {
	if w.err != nil {
		return "", w.err
	}
	enc := w.encryption
	if !w.hasEnc {
		if w.password != "" {
			enc = "WPA"
		} else {
			enc = "NOPASS"
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "WIFI:S:%s;T:%s;", escapeWiFi(w.ssid), enc)
	if w.password != "" {
		fmt.Fprintf(&out, "P:%s;", escapeWiFi(w.password))
	}
	if w.hidden {
		out.WriteString("H:true;")
	}
	out.WriteByte(';')
	return out.String(), nil
}

// String returns the formatted payload or an empty string if invalid.
func (w *WiFi) String() string { p, _ := w.Payload(); return p }

func escapeWiFi(v string) string {
	var b strings.Builder
	b.Grow(len(v))
	for _, ch := range v {
		switch ch {
		case '\\', ';', ':', ',':
			b.WriteByte('\\')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// Email builds a mailto: QR payload with optional subject, body, CC, and BCC.
type Email struct {
	address string
	subject string
	body    string
	cc      string
	bcc     string
	err     error
}

// NewEmail creates an Email payload builder and validates the recipient address.
func NewEmail(address string) *Email {
	e := &Email{address: address}
	if !isValidEmail(address) {
		e.err = wrapDataTypeErr("Email", fmt.Sprintf("invalid email address %q", address))
	}
	return e
}

func (e *Email) clone() *Email { cp := *e; return &cp }

// Subject sets the email subject line.
func (e *Email) Subject(subject string) *Email {
	next := e.clone()
	next.subject = subject
	return next
}

// Body sets the email body text.
func (e *Email) Body(body string) *Email {
	next := e.clone()
	next.body = body
	return next
}

// CC sets and validates the CC recipient address.
func (e *Email) CC(cc string) *Email {
	next := e.clone()
	if next.err != nil {
		return next
	}
	if !isValidEmail(cc) {
		next.err = wrapDataTypeErr("Email", fmt.Sprintf("invalid CC email address %q", cc))
		return next
	}
	next.cc = cc
	return next
}

// BCC sets and validates the BCC recipient address.
func (e *Email) BCC(bcc string) *Email {
	next := e.clone()
	if next.err != nil {
		return next
	}
	if !isValidEmail(bcc) {
		next.err = wrapDataTypeErr("Email", fmt.Sprintf("invalid BCC email address %q", bcc))
		return next
	}
	next.bcc = bcc
	return next
}

// Payload encodes the mailto: URI or returns a validation error.
func (e *Email) Payload() (string, error) {
	if e.err != nil {
		return "", e.err
	}
	var params [][2]string
	if e.subject != "" {
		params = append(params, [2]string{"subject", e.subject})
	}
	if e.body != "" {
		params = append(params, [2]string{"body", e.body})
	}
	if e.cc != "" {
		params = append(params, [2]string{"cc", e.cc})
	}
	if e.bcc != "" {
		params = append(params, [2]string{"bcc", e.bcc})
	}
	if len(params) == 0 {
		return "mailto:" + e.address, nil
	}
	return "mailto:" + e.address + "?" + encodeQueryParams(params), nil
}

// String returns the formatted mailto: URI or empty string if invalid.
func (e *Email) String() string { p, _ := e.Payload(); return p }

// PhoneNumber builds a tel: telephone QR payload.
type PhoneNumber struct {
	cleaned string
	err     error
}

// NewPhoneNumber creates and validates a PhoneNumber payload.
func NewPhoneNumber(phone string) *PhoneNumber {
	cleaned, err := validatePhoneNumber(phone, "PhoneNumber")
	return &PhoneNumber{cleaned: cleaned, err: err}
}

// Payload returns the tel: URI or a validation error.
func (p *PhoneNumber) Payload() (string, error) {
	if p.err != nil {
		return "", p.err
	}
	return "tel:" + p.cleaned, nil
}

// String returns the tel: URI or empty string if invalid.
func (p *PhoneNumber) String() string { v, _ := p.Payload(); return v }

// SMS builds an sms: QR payload with an optional pre-filled message.
type SMS struct {
	phone   string
	message string
	err     error
}

// NewSMS creates an SMS payload builder and validates the phone number.
func NewSMS(phone string) *SMS {
	cleaned, err := validatePhoneNumber(phone, "SMS")
	return &SMS{phone: cleaned, err: err}
}

// Message attaches a pre-filled SMS message body.
func (s *SMS) Message(message string) *SMS {
	cp := *s
	cp.message = message
	return &cp
}

// Payload returns the sms: URI or a validation error.
func (s *SMS) Payload() (string, error) {
	if s.err != nil {
		return "", s.err
	}
	uri := "sms:" + s.phone
	if s.message != "" {
		return uri + "?" + encodeQueryParams([][2]string{{"body", s.message}}), nil
	}
	return uri, nil
}

// String returns the sms: URI or empty string if invalid.
func (s *SMS) String() string { p, _ := s.Payload(); return p }

// WhatsApp builds a WhatsApp click-to-chat QR payload (https://wa.me/...).
type WhatsApp struct {
	phone   string
	message string
	err     error
}

// NewWhatsApp creates a WhatsApp payload builder and validates the phone number.
func NewWhatsApp(phone string) *WhatsApp {
	trimmed := strings.TrimSpace(phone)
	if trimmed == "" {
		return &WhatsApp{err: wrapDataTypeErr("WhatsApp", "WhatsApp phone number cannot be empty")}
	}
	cleaned, err := validatePhoneNumber(trimmed, "WhatsApp")
	return &WhatsApp{phone: strings.TrimPrefix(cleaned, "+"), err: err}
}

// Message attaches a pre-filled WhatsApp message.
func (w *WhatsApp) Message(message string) *WhatsApp {
	cp := *w
	cp.message = message
	return &cp
}

// Payload returns the WhatsApp click-to-chat URL or a validation error.
func (w *WhatsApp) Payload() (string, error) {
	if w.err != nil {
		return "", w.err
	}
	uri := "https://wa.me/" + w.phone
	if w.message != "" {
		return uri + "?" + encodeQueryParams([][2]string{{"text", w.message}}), nil
	}
	return uri, nil
}

// String returns the WhatsApp URL or empty string if invalid.
func (w *WhatsApp) String() string { p, _ := w.Payload(); return p }

// Telegram builds a Telegram profile link QR payload (https://t.me/<username>).
type Telegram struct {
	username string
	err      error
}

// NewTelegram creates a Telegram payload builder after stripping any leading '@'.
func NewTelegram(username string) *Telegram {
	cleaned := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if !isValidTelegramUsername(cleaned) {
		return &Telegram{err: wrapDataTypeErr("Telegram", fmt.Sprintf("invalid Telegram username format: %q", username))}
	}
	return &Telegram{username: cleaned}
}

func isValidTelegramUsername(s string) bool {
	if len(s) < 5 || len(s) > 32 {
		return false
	}
	first := s[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// Payload returns the Telegram profile URL or a validation error.
func (t *Telegram) Payload() (string, error) {
	if t.err != nil {
		return "", t.err
	}
	return "https://t.me/" + t.username, nil
}

// String returns the Telegram URL or empty string if invalid.
func (t *Telegram) String() string { p, _ := t.Payload(); return p }
