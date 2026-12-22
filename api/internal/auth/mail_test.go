package auth

import (
	"context"
	"errors"
	"mime"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestMailTranslations(t *testing.T) {
	for _, locale := range []string{"ru", "en", "es", "pt-BR", "de", "fr", "zh-CN", "malformed\r\nBcc: spam@example.test"} {
		ctx := WithMailLocale(t.Context(), locale)
		raw := loginMessage(ctx, "study@localhost", "alice@example.test", "001234")
		head, body, ok := strings.Cut(raw, "\r\n\r\n")
		if !ok || body != "001234\r\n" || strings.Count(head, "\r\n") != 3 {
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
			msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := msg.Header.Date(); err != nil {
				t.Fatal(err)
			}
			if msg.Header.Get("From") != tc.from || msg.Header.Get("To") != "alice@example.test" ||
				msg.Header.Get("Subject") != mailSubject(ctx) || !strings.HasSuffix(string(raw), "\n\n001234\n") {
				t.Fatal("incorrect login message")
			}
		})
	}
}
