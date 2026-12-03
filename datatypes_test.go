package qrcode_test

import (
	"math"
	"strings"
	"testing"
	"time"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

func TestDataTypeFunc(t *testing.T) {
	t.Parallel()

	fn := qrcode.DataTypeFunc(func() (string, error) {
		return "custom:payload", nil
	})
	got, err := fn.Payload()
	if err != nil || got != "custom:payload" {
		t.Fatalf("DataTypeFunc.Payload() = %q, %v", got, err)
	}

	var nilFn qrcode.DataTypeFunc
	if _, err := nilFn.Payload(); err == nil {
		t.Error("nil DataTypeFunc expected error")
	}
}

func TestBTCDataType(t *testing.T) {
	t.Parallel()

	p, err := qrcode.NewBTC("  1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa  ", 1.5).
		Label("Satoshi Nakamoto").
		Message("Donation for project").
		ReturnAddress("1ReturnAddressHere").
		Payload()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "bitcoin:1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa?amount=1.5&label=Satoshi%20Nakamoto&message=Donation%20for%20project&r=1ReturnAddressHere"
	if p != want {
		t.Errorf("got %q, want %q", p, want)
	}

	p2, err := qrcode.NewBTC("1Address", "0.00000001").Payload()
	if err != nil || p2 != "bitcoin:1Address?amount=0.00000001" {
		t.Errorf("got %q, %v", p2, err)
	}

	for _, bad := range []*qrcode.BTC{
		qrcode.NewBTC("   ", 1.0),
		qrcode.NewBTC("1Addr", -0.5),
		qrcode.NewBTC("1Addr", "1.5abc"),
		qrcode.NewBTC("1Addr", math.NaN()),
	} {
		if _, err := bad.Payload(); err == nil {
			t.Errorf("expected error for invalid BTC: %+v", bad)
		}
	}
}

func TestEthereumDataType(t *testing.T) {
	t.Parallel()

	p1, err := qrcode.NewEthereum("  0x71C7656EC7ab88b098defB751B7401B5f6d8976F  ").Payload()
	if err != nil || p1 != "ethereum:0x71C7656EC7ab88b098defB751B7401B5f6d8976F" {
		t.Errorf("got %q, %v", p1, err)
	}

	p2, err := qrcode.NewEthereumWithAmount("0x71C7656EC7ab88b098defB751B7401B5f6d8976F", 1e-18).Payload()
	if err != nil || p2 != "ethereum:0x71C7656EC7ab88b098defB751B7401B5f6d8976F?amount=0.000000000000000001" {
		t.Errorf("got %q, %v", p2, err)
	}

	p3, err := qrcode.NewEthereum("0x123").Amount("0").Payload()
	if err != nil || p3 != "ethereum:0x123?amount=0" {
		t.Errorf("got %q, %v", p3, err)
	}

	for _, bad := range []*qrcode.Ethereum{
		qrcode.NewEthereum(""),
		qrcode.NewEthereumWithAmount("0x123", "-1"),
		qrcode.NewEthereumWithAmount("0x123", "1e-18"),
		qrcode.NewEthereumWithAmount("0x123", -0.5),
	} {
		if _, err := bad.Payload(); err == nil {
			t.Errorf("expected error for invalid Ethereum")
		}
	}
}

func TestEmailDataType(t *testing.T) {
	t.Parallel()

	p, err := qrcode.NewEmail("test@example.com").
		Subject("Hello World").
		Body("This is the body").
		CC("cc@example.com").
		BCC("bcc@example.com").
		Payload()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "mailto:test@example.com?subject=Hello%20World&body=This%20is%20the%20body&cc=cc%40example.com&bcc=bcc%40example.com"
	if p != want {
		t.Errorf("got %q, want %q", p, want)
	}

	if _, err := qrcode.NewEmail("bad").Payload(); err == nil {
		t.Error("expected invalid email error")
	}
	if _, err := qrcode.NewEmail("a@b.com").CC("bad").Payload(); err == nil {
		t.Error("expected invalid CC error")
	}
	if _, err := qrcode.NewEmail("a@b.com").BCC("bad").Payload(); err == nil {
		t.Error("expected invalid BCC error")
	}
}

func TestGeoDataType(t *testing.T) {
	t.Parallel()

	p, err := qrcode.NewGeo(37.7749, -122.4194).Name("Golden Gate Bridge").Payload()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != "geo:37.7749,-122.4194?name=Golden%20Gate%20Bridge" {
		t.Errorf("got %q", p)
	}

	p0, err := qrcode.NewGeo(1e-11, -1e-11).Payload()
	if err != nil || p0 != "geo:0,0" {
		t.Errorf("got %q, %v", p0, err)
	}

	if _, err := qrcode.NewGeo(91, 0).Payload(); err == nil {
		t.Error("expected latitude > 90 error")
	}
	if _, err := qrcode.NewGeo(0, -181).Payload(); err == nil {
		t.Error("expected longitude < -180 error")
	}
	if _, err := qrcode.NewGeo(math.NaN(), 0).Payload(); err == nil {
		t.Error("expected NaN error")
	}
}

func TestPhoneSMSWhatsAppTelegramDataTypes(t *testing.T) {
	t.Parallel()

	tel, err := qrcode.NewPhoneNumber("+1 (555) 123-4567").Payload()
	if err != nil || tel != "tel:+15551234567" {
		t.Errorf("PhoneNumber = %q, %v", tel, err)
	}
	if _, err := qrcode.NewPhoneNumber("abc").Payload(); err == nil {
		t.Error("expected invalid phone error")
	}

	sms, err := qrcode.NewSMS("+1 555 123 4567").Message("Hello there").Payload()
	if err != nil || sms != "sms:+15551234567?body=Hello%20there" {
		t.Errorf("SMS = %q, %v", sms, err)
	}

	wa, err := qrcode.NewWhatsApp("+1 555 123 4567").Message("Hi!").Payload()
	if err != nil || wa != "https://wa.me/15551234567?text=Hi%21" {
		t.Errorf("WhatsApp = %q, %v", wa, err)
	}

	tg, err := qrcode.NewTelegram(" @linkxtr ").Payload()
	if err != nil || tg != "https://t.me/linkxtr" {
		t.Errorf("Telegram = %q, %v", tg, err)
	}
	if _, err := qrcode.NewTelegram("ab").Payload(); err == nil {
		t.Error("expected short telegram username error")
	}
}

func TestWiFiMeCardVCardCalendarDataTypes(t *testing.T) {
	t.Parallel()

	wifi, err := qrcode.NewWiFi("My;Net:1").Encryption("WPA2").Password("p@ss,1").Hidden(true).Payload()
	if err != nil {
		t.Fatalf("WiFi error: %v", err)
	}
	wantWiFi := `WIFI:S:My\;Net\:1;T:WPA;P:p@ss\,1;H:true;;`
	if wifi != wantWiFi {
		t.Errorf("WiFi = %q, want %q", wifi, wantWiFi)
	}
	if _, err := qrcode.NewWiFi("Open").Encryption("NOPASS").Password("secret").Payload(); err == nil {
		t.Error("expected NOPASS with password error")
	}
	if _, err := qrcode.NewWiFi("MyNet").Encryption("TKIP").Payload(); err == nil {
		t.Error("expected invalid encryption error")
	}

	mc, err := qrcode.NewMeCard("Doe,John;Jr").Phone("+1555").Email("a@b.com").URL("https://linkx.tr?a=1;b=2").Payload()
	if err != nil {
		t.Fatalf("MeCard error: %v", err)
	}
	if !strings.HasPrefix(mc, `MECARD:N:Doe,John\;Jr;`) || !strings.HasSuffix(mc, ";;") {
		t.Errorf("unexpected MeCard: %q", mc)
	}

	vc, err := qrcode.NewVCard("Khaled Sadek").
		FirstName("Khaled").
		LastName("Sadek").
		Company("Linkxtr").
		Job("Founder").
		EmailWork("hi@linkx.tr").
		PhoneCell("+201000000000").
		Address("Cairo, Egypt").
		Note("Line 1\nLine 2").
		Payload()
	if err != nil {
		t.Fatalf("VCard error: %v", err)
	}
	if !strings.Contains(vc, "BEGIN:VCARD\r\nVERSION:3.0\r\n") || !strings.Contains(vc, `ADR:;;Cairo\, Egypt;;;;`) || !strings.Contains(vc, `NOTE:Line 1\nLine 2`) {
		t.Errorf("unexpected VCard:\n%s", vc)
	}

	start := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 5, 1, 11, 30, 0, 0, time.UTC)
	ev := qrcode.NewCalendarEvent("Product Launch; v1", start, end).
		Description("Live stream\nOnline").
		Location("Cairo, EG").
		UID("launch-1\r\ninjected")
	cal, err := ev.Payload()
	if err != nil {
		t.Fatalf("CalendarEvent error: %v", err)
	}
	if !strings.Contains(cal, "UID:launch-1injected\r\n") ||
		!strings.Contains(cal, "DTSTART:20260501T100000Z\r\n") ||
		!strings.Contains(cal, "DTEND:20260501T113000Z\r\n") ||
		!strings.Contains(cal, `SUMMARY:Product Launch\; v1`) {
		t.Errorf("unexpected CalendarEvent:\n%s", cal)
	}

	if _, err := qrcode.NewCalendarEvent("Bad", "2026-05-01T12:00:00Z", "2026-05-01T10:00:00Z").Payload(); err == nil {
		t.Error("expected end <= start error")
	}
}
