package auth

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func verifyLoginMail(t *testing.T, raw []byte, from, locale string) {
	t.Helper()
	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := msg.Header.Date(); err != nil {
		t.Fatal(err)
	}
	sender, err := mail.ParseAddress(msg.Header.Get("From"))
	if err != nil || sender.Address != from || sender.Name != "study" || msg.Header.Get("To") != "alice@example.test" || msg.Header.Get("Bcc") != "" {
		t.Fatal("bad envelope headers")
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	copy := translations[locale]
	if err != nil || subject == "" || subject != copy.Title || strings.Contains(subject, "001234") {
		t.Fatal("bad subject")
	}
	typ, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || typ != "multipart/alternative" || msg.Header.Get("MIME-Version") != "1.0" {
		t.Fatal("missing alternative")
	}
	parts := multipart.NewReader(msg.Body, params["boundary"])
	for _, kind := range []string{"text/plain", "text/html"} {
		part, err := parts.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		mt, p, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if err != nil || mt != kind || p["charset"] != "utf-8" {
			t.Fatal("incorrect MIME part")
		}
		data, err := io.ReadAll(part)
		body := string(data)
		if err != nil || strings.Count(body, "001234") != 1 || !strings.Contains(body, copy.Title) || !strings.Contains(body, copy.Safety) || !strings.Contains(body, copy.Expiry) || !strings.Contains(body, "10") {
			t.Fatalf("incorrect %s body for %s", kind, locale)
		}
		if kind == "text/html" && (!strings.Contains(body, `lang="`+locale+`"`) || strings.Contains(body, "<script") || strings.Contains(body, "<img")) {
			t.Fatal("unsafe or unlocalized HTML")
		}
	}
	if _, err := parts.NextPart(); err != io.EOF {
		t.Fatal("unclosed or extra part")
	}
}

func TestMailTranslations(t *testing.T) {
	for _, locale := range []string{"ru", "en", "es", "pt-BR", "de", "fr", "zh-CN", "malformed\r\nBcc: spam@example.test", ""} {
		ctx := t.Context()
		if locale != "" {
			ctx = WithMailLocale(ctx, locale)
		}
		raw, err := loginMessage(ctx, "study@localhost", "alice@example.test", "001234")
		if err != nil {
			t.Fatal(err)
		}
		if locale == "" || strings.Contains(locale, "\r") {
			locale = "ru"
		}
		verifyLoginMail(t, raw, "study@localhost", locale)
	}
}

func TestPostfixMailValidation(t *testing.T) {
	invalid := []string{"", "study@localhost", "a@-example.test", "a@example.test\r\nBcc: b@example.test", strings.Repeat("a", 65) + "@example.test"}
	send, err := PostfixMail("study@example.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, addr := range invalid {
		if _, err := PostfixMail(addr); err == nil {
			t.Errorf("accepted sender %q", addr)
		}
	}
	// A canceled context ensures malformed inputs can never reach a real listener.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	check := func(email, code string) {
		t.Helper()
		if err := send(ctx, email, code); err == nil || errors.Is(err, context.Canceled) {
			t.Error("expected rejection before dial")
		}
	}
	for _, addr := range invalid {
		check(addr, "001234")
	}
	for _, code := range []string{"12345", "1234567", "12345a", "123456\r\nX: y"} {
		check("alice@example.test", code)
	}
}

func TestMailSMTP(t *testing.T) {
	for _, tc := range []struct {
		from, reply string
		wantErr     bool
	}{
		{"study@localhost", "250 OK", false},
		{"study@example.test", "250 OK", false},
		{"study@example.test", "554 rejected", true},
	} {
		t.Run(tc.from+" "+tc.reply, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			deadline := time.Now().Add(5 * time.Second)
			if err := listener.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			addr := listener.Addr().String()
			var send Sender
			if tc.from == "study@localhost" {
				send, err = LocalMail(addr)
			} else {
				send, err = loopbackMail(addr, tc.from)
			}
			if err != nil {
				t.Fatal(err)
			}
			ctx := WithMailLocale(t.Context(), "es")
			done := make(chan error, 1)
			go func() { done <- send(ctx, "alice@example.test", "001234") }()
			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if err := conn.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			smtp := textproto.NewConn(conn)
			for _, want := range []string{"EHLO localhost", "MAIL FROM:<" + tc.from + ">", "RCPT TO:<alice@example.test>", "DATA"} {
				reply := "250 OK"
				if want == "EHLO localhost" {
					reply = "220 ready"
				}
				if err := smtp.PrintfLine("%s", reply); err != nil {
					t.Fatal(err)
				}
				if line, err := smtp.ReadLine(); err != nil || line != want {
					t.Fatalf("want %q, got %q (%v)", want, line, err)
				}
			}
			if err := smtp.PrintfLine("354 send message"); err != nil {
				t.Fatal(err)
			}
			raw, err := smtp.ReadDotBytes()
			if err != nil {
				t.Fatal(err)
			}
			if err := smtp.PrintfLine("%s", tc.reply); err != nil {
				t.Fatal(err)
			}
			if err := <-done; (err != nil) != tc.wantErr {
				t.Fatalf("unexpected delivery result: %v", err)
			}
			verifyLoginMail(t, raw, tc.from, "es")
		})
	}
}
