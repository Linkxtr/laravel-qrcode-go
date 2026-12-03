package qrcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Geo builds a geographic coordinate QR payload (geo:lat,lng[?name=...]).
type Geo struct {
	latitude  float64
	longitude float64
	name      string
	hasName   bool
	err       error
}

// NewGeo creates a Geo payload builder, validating latitude in [-90, 90] and longitude in [-180, 180].
func NewGeo(latitude, longitude float64) *Geo {
	g := &Geo{latitude: latitude, longitude: longitude}
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		g.err = wrapDataTypeErr("Geo", fmt.Sprintf("latitude must be between -90 and 90, got %v", latitude))
		return g
	}
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		g.err = wrapDataTypeErr("Geo", fmt.Sprintf("longitude must be between -180 and 180, got %v", longitude))
		return g
	}
	return g
}

// Name sets an optional location label.
func (g *Geo) Name(name string) *Geo {
	cp := *g
	cp.name = name
	cp.hasName = true
	return &cp
}

// Payload returns the geo: URI or a validation error.
func (g *Geo) Payload() (string, error) {
	if g.err != nil {
		return "", g.err
	}
	base := "geo:" + formatCoord(g.latitude) + "," + formatCoord(g.longitude)
	if g.hasName {
		return base + "?" + encodeQueryParams([][2]string{{"name", g.name}}), nil
	}
	return base, nil
}

// String returns the geo: URI or empty string if invalid.
func (g *Geo) String() string { p, _ := g.Payload(); return p }

func formatCoord(v float64) string {
	if math.Abs(v) < 1e-10 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// MeCard builds a MeCard contact QR payload (MECARD:N:...;;).
type MeCard struct {
	name          string
	phone         string
	email         string
	url           string
	address       string
	reading       string
	nickname      string
	phone2        string
	phone3        string
	videoPhone    string
	note          string
	birthday      string
	postOfficeBox string
	err           error
}

// NewMeCard creates a MeCard payload builder with the required contact name.
func NewMeCard(name string) *MeCard {
	m := &MeCard{name: name}
	if name == "" {
		m.err = wrapDataTypeErr("MeCard", "MeCard name must be a non-empty string")
	}
	return m
}

func (m *MeCard) clone() *MeCard { cp := *m; return &cp }

// Phone sets primary telephone (TEL:).
func (m *MeCard) Phone(v string) *MeCard { n := m.clone(); n.phone = v; return n }

// Email sets email address (EMAIL:).
func (m *MeCard) Email(v string) *MeCard { n := m.clone(); n.email = v; return n }

// URL sets website URL (URL:).
func (m *MeCard) URL(v string) *MeCard { n := m.clone(); n.url = v; return n }

// Address sets street address (ADR:).
func (m *MeCard) Address(v string) *MeCard { n := m.clone(); n.address = v; return n }

// Reading sets phonetic name reading (SOUND:).
func (m *MeCard) Reading(v string) *MeCard { n := m.clone(); n.reading = v; return n }

// Nickname sets nickname (NICKNAME:).
func (m *MeCard) Nickname(v string) *MeCard { n := m.clone(); n.nickname = v; return n }

// Phone2 sets secondary telephone (TEL:).
func (m *MeCard) Phone2(v string) *MeCard { n := m.clone(); n.phone2 = v; return n }

// Phone3 sets tertiary telephone (TEL:).
func (m *MeCard) Phone3(v string) *MeCard { n := m.clone(); n.phone3 = v; return n }

// VideoPhone sets videophone number (TEL-AV:).
func (m *MeCard) VideoPhone(v string) *MeCard { n := m.clone(); n.videoPhone = v; return n }

// Note sets memo note (NOTE:).
func (m *MeCard) Note(v string) *MeCard { n := m.clone(); n.note = v; return n }

// Birthday sets birthday (BDAY:).
func (m *MeCard) Birthday(v string) *MeCard { n := m.clone(); n.birthday = v; return n }

// PostOfficeBox sets post office box (POBOX:).
func (m *MeCard) PostOfficeBox(v string) *MeCard { n := m.clone(); n.postOfficeBox = v; return n }

// Payload encodes the MeCard string or returns a validation error.
func (m *MeCard) Payload() (string, error) {
	if m.err != nil {
		return "", m.err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "MECARD:N:%s;", escapeChars(m.name, `\;:`))
	pushMeCardField(&out, "SOUND", m.reading, escapeMeCardValue)
	pushMeCardField(&out, "NICKNAME", m.nickname, escapeMeCardValue)
	pushMeCardField(&out, "TEL", m.phone, escapeMeCardValue)
	pushMeCardField(&out, "TEL", m.phone2, escapeMeCardValue)
	pushMeCardField(&out, "TEL", m.phone3, escapeMeCardValue)
	pushMeCardField(&out, "TEL-AV", m.videoPhone, escapeMeCardValue)
	pushMeCardField(&out, "EMAIL", m.email, escapeMeCardValue)
	pushMeCardField(&out, "NOTE", m.note, escapeMeCardValue)
	pushMeCardField(&out, "BDAY", m.birthday, escapeMeCardValue)
	pushMeCardField(&out, "ADR", m.address, escapeMeCardValue)
	pushMeCardField(&out, "POBOX", m.postOfficeBox, escapeMeCardValue)
	pushMeCardField(&out, "URL", m.url, func(s string) string { return escapeChars(s, `\;`) })
	out.WriteByte(';')
	return out.String(), nil
}

// String returns the MeCard string or empty string if invalid.
func (m *MeCard) String() string { p, _ := m.Payload(); return p }

func pushMeCardField(out *strings.Builder, tag, val string, escaper func(string) string) {
	if val != "" {
		fmt.Fprintf(out, "%s:%s;", tag, escaper(val))
	}
}

func escapeMeCardValue(v string) string { return escapeChars(v, `\;:,`) }

func escapeChars(v, targets string) string {
	var b strings.Builder
	b.Grow(len(v))
	for _, ch := range v {
		if strings.ContainsRune(targets, ch) {
			b.WriteByte('\\')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// VCard builds a vCard 3.0 contact QR payload.
type VCard struct {
	name      string
	phone     string
	email     string
	company   string
	job       string
	firstName string
	lastName  string
	emailWork string
	emailHome string
	phoneWork string
	phoneHome string
	phoneCell string
	role      string
	address   string
	url       string
	note      string
	birthday  string
	hasFirst  bool
	hasLast   bool
	err       error
}

// NewVCard creates a VCard payload builder with the required formatted name (FN:).
func NewVCard(name string) *VCard {
	v := &VCard{name: name}
	if name == "" {
		v.err = wrapDataTypeErr("VCard", "VCard name must be a non-empty string")
	}
	return v
}

func (v *VCard) clone() *VCard { cp := *v; return &cp }

// Phone sets general telephone (TEL:).
func (v *VCard) Phone(val string) *VCard { n := v.clone(); n.phone = val; return n }

// Email sets general email (EMAIL;type=INTERNET:).
func (v *VCard) Email(val string) *VCard { n := v.clone(); n.email = val; return n }

// Company sets organization (ORG:).
func (v *VCard) Company(val string) *VCard { n := v.clone(); n.company = val; return n }

// Job sets job title (TITLE:).
func (v *VCard) Job(val string) *VCard { n := v.clone(); n.job = val; return n }

// FirstName sets given name (N:).
func (v *VCard) FirstName(val string) *VCard {
	n := v.clone()
	n.firstName = val
	n.hasFirst = true
	return n
}

// LastName sets family name (N:).
func (v *VCard) LastName(val string) *VCard {
	n := v.clone()
	n.lastName = val
	n.hasLast = true
	return n
}

// EmailWork sets work email (EMAIL;type=INTERNET,WORK:).
func (v *VCard) EmailWork(val string) *VCard { n := v.clone(); n.emailWork = val; return n }

// EmailHome sets home email (EMAIL;type=INTERNET,HOME:).
func (v *VCard) EmailHome(val string) *VCard { n := v.clone(); n.emailHome = val; return n }

// PhoneWork sets work telephone (TEL;type=WORK:).
func (v *VCard) PhoneWork(val string) *VCard { n := v.clone(); n.phoneWork = val; return n }

// PhoneHome sets home telephone (TEL;type=HOME:).
func (v *VCard) PhoneHome(val string) *VCard { n := v.clone(); n.phoneHome = val; return n }

// PhoneCell sets mobile telephone (TEL;type=CELL:).
func (v *VCard) PhoneCell(val string) *VCard { n := v.clone(); n.phoneCell = val; return n }

// Role sets role (ROLE:).
func (v *VCard) Role(val string) *VCard { n := v.clone(); n.role = val; return n }

// Address sets street address (ADR:;;<addr>;;;;).
func (v *VCard) Address(val string) *VCard { n := v.clone(); n.address = val; return n }

// URL sets website URL (URL:).
func (v *VCard) URL(val string) *VCard { n := v.clone(); n.url = val; return n }

// Note sets note (NOTE:).
func (v *VCard) Note(val string) *VCard { n := v.clone(); n.note = val; return n }

// Birthday sets birthday (BDAY:).
func (v *VCard) Birthday(val string) *VCard { n := v.clone(); n.birthday = val; return n }

// Payload encodes the vCard 3.0 payload or returns a validation error.
func (v *VCard) Payload() (string, error) {
	if v.err != nil {
		return "", v.err
	}
	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"FN:" + escapeMultilineProp(v.name),
	}
	if v.hasFirst || v.hasLast {
		lines = append(lines, fmt.Sprintf("N:%s;%s;;;", escapeMultilineProp(v.lastName), escapeMultilineProp(v.firstName)))
	}
	lines = appendPropLine(lines, "ORG", v.company)
	lines = appendPropLine(lines, "TITLE", v.job)
	lines = appendPropLine(lines, "ROLE", v.role)
	lines = appendPropLine(lines, "EMAIL;type=INTERNET", v.email)
	lines = appendPropLine(lines, "EMAIL;type=INTERNET,WORK", v.emailWork)
	lines = appendPropLine(lines, "EMAIL;type=INTERNET,HOME", v.emailHome)
	lines = appendPropLine(lines, "TEL", v.phone)
	lines = appendPropLine(lines, "TEL;type=WORK", v.phoneWork)
	lines = appendPropLine(lines, "TEL;type=HOME", v.phoneHome)
	lines = appendPropLine(lines, "TEL;type=CELL", v.phoneCell)
	if v.address != "" {
		lines = append(lines, fmt.Sprintf("ADR:;;%s;;;;", escapeMultilineProp(v.address)))
	}
	lines = appendPropLine(lines, "URL", v.url)
	lines = appendPropLine(lines, "NOTE", v.note)
	lines = appendPropLine(lines, "BDAY", v.birthday)
	lines = append(lines, "END:VCARD", "")
	return strings.Join(lines, "\r\n"), nil
}

// String returns the vCard payload or empty string if invalid.
func (v *VCard) String() string { p, _ := v.Payload(); return p }

func appendPropLine(lines []string, prefix, val string) []string {
	if val != "" {
		return append(lines, prefix+":"+escapeMultilineProp(val))
	}
	return lines
}

func escapeMultilineProp(v string) string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", "\n"), "\r", "\n")
	var b strings.Builder
	b.Grow(len(normalized))
	for _, ch := range normalized {
		switch ch {
		case '\\', ';', ',':
			b.WriteByte('\\')
			b.WriteRune(ch)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(ch)
		}
	}
	return b.String()
}
