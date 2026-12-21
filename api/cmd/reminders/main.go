// Command reminders processes one minute of the local Mailpit schedule.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lnked/study/api/internal/reminders"
)

const mailbox = "127.0.0.1:10291"

type reminder struct{ subject, body string }

var templates = map[string]reminder{
	"ru":    {"study reminder", "Пора вернуться к занятиям в study. Отключить письма можно в настройках профиля."},
	"en":    {"Time to study", "Continue your Go course in study. You can turn off reminders in your profile settings."},
	"es":    {"Hora de estudiar", "Continúa tu curso de Go en study. Puedes desactivar los recordatorios en los ajustes del perfil."},
	"pt-BR": {"Hora de estudar", "Continue seu curso de Go no study. Desative os lembretes nas configurações do perfil."},
	"de":    {"Zeit zum Lernen", "Setze deinen Go-Kurs bei study fort. In den Profileinstellungen kannst du Erinnerungen ausschalten."},
	"fr":    {"Reprendre le cours", "Poursuivez votre cours de Go sur study. Vous pouvez désactiver les rappels dans les paramètres du profil."},
	"zh-CN": {"学习提醒", "请回到 study 继续学习 Go。你可以在个人资料设置中关闭提醒。"},
}

func (m reminder) message() string {
	return "From: study@localhost\r\nSubject: " + mime.QEncoding.Encode("UTF-8", m.subject) + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + m.body + "\r\n"
}

func (m reminder) mail(ctx context.Context, to string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", mailbox)
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, "127.0.0.1")
	if err != nil {
		return err
	}
	if err = client.Mail("study@localhost"); err != nil {
		return err
	}
	if err = client.Rcpt(to); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	_, err = data.Write([]byte(m.message()))
	if err != nil {
		return err
	}
	return data.Close()
}

func run(m reminder, b *bot) error {
	if os.Getenv("STUDY_DEV") != "true" || os.Getenv("STUDY_SMTP_ADDR") != mailbox || os.Getenv("STUDY_DATABASE_URL") == "" {
		return errors.New("requires local study and Mailpit")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := pgxpool.New(ctx, os.Getenv("STUDY_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	now := time.Now()
	sent, err := reminders.Tick(ctx, db, now, m.mail)
	fmt.Printf("Local reminders sent: %d\n", sent)
	if b != nil {
		delivered, botErr := b.tick(ctx, db, now, m.body)
		fmt.Printf("Telegram reminders sent: %d\n", delivered)
		err = errors.Join(err, botErr)
	}
	return err
}
func main() {
	watch := flag.Bool("watch", false, "check the local Mailpit schedule every minute")
	locale := flag.String("locale", "ru", "local reminder language: ru, en, es, pt-BR, de, fr, zh-CN")
	flag.Parse()
	m, ok := templates[*locale]
	if !ok {
		fmt.Fprintln(os.Stderr, "Unsupported reminder locale")
		os.Exit(2)
	}
	b := configuredBot(os.Getenv("STUDY_TELEGRAM_BOT"), os.Getenv("STUDY_TELEGRAM_TOKEN"))
	if b != nil {
		b.id, _ = strconv.ParseInt(os.Getenv("STUDY_TELEGRAM_BOT_ID"), 10, 64)
	}
	for {
		if err := run(m, b); err != nil {
			fmt.Fprintln(os.Stderr, "Local reminder job failed. Check study, Mailpit and optional Telegram configuration.")
			if !*watch {
				os.Exit(1)
			}
		}
		if !*watch {
			return
		}
		now := time.Now()
		time.Sleep(time.Until(now.Truncate(time.Minute).Add(time.Minute)))
	}
}
