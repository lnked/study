package auth

import (
	"context"
	"errors"
	"net"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

type mailLocaleKey struct{}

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
		message, err := loginMessage(ctx, from, email, code)
		if err != nil {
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
		_, err = writer.Write(message)
		if err != nil {
			return err
		}
		return writer.Close()
	}, nil
}
