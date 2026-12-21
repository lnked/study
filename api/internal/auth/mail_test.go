package auth

import (
	"mime"
	"strings"
	"testing"
)

func TestMailTranslations(t *testing.T) {
	for _, locale := range []string{"ru", "en", "es", "pt-BR", "de", "fr", "zh-CN", "malformed\r\nBcc: spam@example.test"} {
		ctx := WithMailLocale(t.Context(), locale)
		raw := loginMessage(ctx, "study@localhost", "alice@example.test", "001234")
		head, body, ok := strings.Cut(raw, "\r\n\r\n")
		if !ok || body != "001234\r\n" || strings.Count(head, "\r\n") != 2 {
			t.Fatal("unexpected OTP format")
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(mailSubject(ctx))
		want := subjects[locale]
		if strings.Contains(locale, "\r") {
			want = "study login"
		}
		if err != nil || subject == "" || subject != want || strings.Contains(raw, "Bcc:") {
			t.Fatalf("invalid subject for %q", locale)
		}
	}
}
