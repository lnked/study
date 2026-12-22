package auth

import (
	"context"
	"errors"
	"mime"
	"net"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

type mailLocaleKey struct{}

// The client can select only an existing subject. Never put request headers
// in the SMTP message. The body stays a single six-digit code.
var subjects = map[string]string{
	"ru":    "study login",
	"en":    "Your study sign-in code",
	"es":    "Tu código de acceso a study",
	"pt-BR": "Seu código de acesso ao study",
	"de":    "Dein Anmeldecode für study",
	"fr":    "Votre code de connexion à study",
	"zh-CN": "study 登录验证码",
}

func WithMailLocale(ctx context.Context, locale string) context.Context {
	if _, ok := subjects[locale]; !ok {
		locale = "ru"
	}
	return context.WithValue(ctx, mailLocaleKey{}, locale)
}
func mailSubject(ctx context.Context) string {
	locale, _ := ctx.Value(mailLocaleKey{}).(string)
	if subject, ok := subjects[locale]; ok {
		return mime.QEncoding.Encode("UTF-8", subject)
	}
	return subjects["ru"]
}

// LocalMail is only for a loopback development mailbox.
func LocalMail(addr string) (Sender, error) {
	return loopbackMail(addr, "study@localhost")
}

// PostfixMail submits OTPs only to the dedicated local Postfix listener.
func PostfixMail(from string) (Sender, error) {
	if !validMailbox(from) {
		return nil, errors.New("invalid Postfix sender")
	}
	return loopbackMail("127.0.0.1:2525", from)
}

func validMailbox(address string) bool {
	return len(address) <= 254 && strings.IndexByte(address, '@') <= 64 &&
		emailPattern.MatchString(address)
}

var otpPattern = regexp.MustCompile(`^[0-9]{6}$`)

func loopbackMail(addr, from string) (Sender, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || !net.ParseIP(host).IsLoopback() || port == "" {
		return nil, errors.New("invalid local SMTP address")
	}
	return func(ctx context.Context, email, code string) error {
		if !validMailbox(email) || !otpPattern.MatchString(code) {
			return errors.New("invalid login message")
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
		if err != nil {
			return err
		}
		defer conn.Close()
		deadline, _ := ctx.Deadline()
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		if err := client.Mail(from); err != nil {
			return err
		}
		if err := client.Rcpt(email); err != nil {
			return err
		}
		writer, err := client.Data()
		if err != nil {
			return err
		}
		_, err = writer.Write([]byte(loginMessage(ctx, from, email, code)))
		if err != nil {
			return err
		}
		return writer.Close()
	}, nil
}

func loginMessage(ctx context.Context, from, email, code string) string {
	return "Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\nFrom: " + from + "\r\nTo: " + email + "\r\nSubject: " + mailSubject(ctx) + "\r\n\r\n" + code + "\r\n"
}
