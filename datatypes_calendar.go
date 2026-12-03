package qrcode

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CalendarTimestamp represents a UTC timestamp in whole seconds for CalendarEvent.
type CalendarTimestamp struct {
	unixSeconds int64
}

// CalendarTimestampFromUnix creates a CalendarTimestamp from Unix epoch seconds.
func CalendarTimestampFromUnix(unixSeconds int64) CalendarTimestamp {
	return CalendarTimestamp{unixSeconds: unixSeconds}
}

// Unix returns the timestamp in Unix epoch seconds.
func (t CalendarTimestamp) Unix() int64 { return t.unixSeconds }

// FormatICalUTC formats the timestamp as YYYYMMDDTHHMMSSZ in UTC.
func (t CalendarTimestamp) FormatICalUTC() string {
	return time.Unix(t.unixSeconds, 0).UTC().Format("20060102T150405Z")
}

// ParseCalendarTimestamp parses time.Time, int64/int Unix timestamps, CalendarTimestamp,
// or ISO-8601 / RFC 3339 / YYYY-MM-DD / YYYYMMDDTHHMMSSZ strings.
func ParseCalendarTimestamp(input any) (CalendarTimestamp, error) {
	switch v := input.(type) {
	case CalendarTimestamp:
		return v, nil
	case time.Time:
		return CalendarTimestamp{unixSeconds: v.Unix()}, nil
	case int64:
		return CalendarTimestamp{unixSeconds: v}, nil
	case int:
		return CalendarTimestamp{unixSeconds: int64(v)}, nil
	case string:
		return parseCalendarTimestampString(v)
	default:
		return CalendarTimestamp{}, wrapDataTypeErr("CalendarEvent", fmt.Sprintf("unsupported timestamp type %T", input))
	}
}

func parseCalendarTimestampString(raw string) (CalendarTimestamp, error) {
	s := strings.TrimSpace(raw)
	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"20060102T150405Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, s); err == nil {
			return CalendarTimestamp{unixSeconds: parsed.Unix()}, nil
		}
	}
	return CalendarTimestamp{}, wrapDataTypeErr("CalendarEvent", fmt.Sprintf("invalid date/time %q", raw))
}

// CalendarEvent builds an iCalendar (VCALENDAR/VEVENT) QR payload.
type CalendarEvent struct {
	summary     string
	start       CalendarTimestamp
	end         CalendarTimestamp
	description string
	location    string
	customUID   string
	err         error
}

// NewCalendarEvent creates a CalendarEvent builder, validating non-empty summary and end > start.
func NewCalendarEvent(summary string, start, end any) *CalendarEvent {
	ev := &CalendarEvent{summary: summary}
	if summary == "" {
		ev.err = wrapDataTypeErr("CalendarEvent", "the summary must be a non-empty string")
		return ev
	}
	startTS, err := ParseCalendarTimestamp(start)
	if err != nil {
		ev.err = err
		return ev
	}
	endTS, err := ParseCalendarTimestamp(end)
	if err != nil {
		ev.err = err
		return ev
	}
	if endTS.unixSeconds <= startTS.unixSeconds {
		ev.err = wrapDataTypeErr("CalendarEvent", "the end date must be after the start date")
		return ev
	}
	ev.start = startTS
	ev.end = endTS
	return ev
}

func (e *CalendarEvent) clone() *CalendarEvent { cp := *e; return &cp }

// Description sets the VEVENT DESCRIPTION property.
func (e *CalendarEvent) Description(desc string) *CalendarEvent {
	n := e.clone()
	n.description = desc
	return n
}

// Location sets the VEVENT LOCATION property.
func (e *CalendarEvent) Location(loc string) *CalendarEvent {
	n := e.clone()
	n.location = loc
	return n
}

// UID sets a custom VEVENT UID (CR/LF characters are stripped to prevent injection).
func (e *CalendarEvent) UID(uid string) *CalendarEvent {
	n := e.clone()
	n.customUID = uid
	return n
}

// ResolvedUID returns the sanitized custom UID or a deterministic SHA-256 content UID.
func (e *CalendarEvent) ResolvedUID() string {
	if e.customUID != "" {
		sanitized := strings.NewReplacer("\r", "", "\n", "").Replace(e.customUID)
		if sanitized != "" {
			return sanitized
		}
	}
	h := sha256.New()
	h.Write([]byte(e.summary))
	h.Write([]byte(strconv.FormatInt(e.start.unixSeconds, 10)))
	h.Write([]byte(strconv.FormatInt(e.end.unixSeconds, 10)))
	if e.description != "" {
		h.Write([]byte(e.description))
	}
	if e.location != "" {
		h.Write([]byte(e.location))
	}
	digest := hex.EncodeToString(h.Sum(nil))
	return digest[:40] + "@linkxtr-qrcode"
}

// PayloadWithTimestamp renders the iCalendar payload with an explicit DTSTAMP.
func (e *CalendarEvent) PayloadWithTimestamp(dtstamp CalendarTimestamp) (string, error) {
	if e.err != nil {
		return "", e.err
	}
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//Linkxtr//LaravelQrCode//EN",
		"BEGIN:VEVENT",
		"UID:" + e.ResolvedUID(),
		"DTSTAMP:" + dtstamp.FormatICalUTC(),
		"SUMMARY:" + escapeMultilineProp(e.summary),
	}
	if e.description != "" {
		lines = append(lines, "DESCRIPTION:"+escapeMultilineProp(e.description))
	}
	if e.location != "" {
		lines = append(lines, "LOCATION:"+escapeMultilineProp(e.location))
	}
	lines = append(lines,
		"DTSTART:"+e.start.FormatICalUTC(),
		"DTEND:"+e.end.FormatICalUTC(),
		"END:VEVENT",
		"END:VCALENDAR",
		"",
	)
	return strings.Join(lines, "\r\n"), nil
}

// Payload encodes the iCalendar payload using the current UTC time for DTSTAMP.
func (e *CalendarEvent) Payload() (string, error) {
	return e.PayloadWithTimestamp(CalendarTimestamp{unixSeconds: time.Now().Unix()})
}

// String returns the iCalendar payload or empty string if invalid.
func (e *CalendarEvent) String() string { p, _ := e.Payload(); return p }
