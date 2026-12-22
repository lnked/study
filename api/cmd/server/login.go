package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/httpapi"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runnerclient"
)

func configureLogin(catalog course.Course) (httpapi.Login, error) {
	login := httpapi.Login{Origin: os.Getenv("STUDY_ORIGIN"), Dev: os.Getenv("STUDY_DEV") == "true"}
	dsn := os.Getenv("STUDY_DATABASE_URL")
	if dsn == "" {
		if login.Origin == "" {
			login.Origin = "http://127.0.0.1:5191"
		}
		return login, nil
	}
	sender, err := configureTransport(&login)
	if err != nil {
		return login, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return login, errors.New("invalid STUDY_DATABASE_URL")
	}
	login.Service, err = auth.New(ctx, pool, os.Getenv("STUDY_AUTH_SECRET"), sender)
	if err == nil {
		login.Progress, err = progress.New(ctx, pool, catalog)
	}
	if err != nil {
		pool.Close()
		return login, errors.New("check study database access and STUDY_AUTH_SECRET")
	}
	return login, nil
}

func localOrigin(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme+"://"+u.Host != raw || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

var dnsName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

func configureTransport(login *httpapi.Login) (auth.Sender, error) {
	var sender auth.Sender
	var err error
	socket := os.Getenv("STUDY_RUNNER_SOCKET")
	if login.Dev {
		if !localOrigin(login.Origin) {
			return nil, errors.New("local authentication requires loopback STUDY_ORIGIN")
		}
		login.AdminEmail = os.Getenv("STUDY_ADMIN_EMAIL")
		login.TelegramBot = os.Getenv("STUDY_TELEGRAM_BOT")
		login.TelegramID, _ = strconv.ParseInt(os.Getenv("STUDY_TELEGRAM_BOT_ID"), 10, 64)
		sender, err = auth.LocalMail(os.Getenv("STUDY_SMTP_ADDR"))
	} else {
		host, https := strings.CutPrefix(login.Origin, "https://")
		if os.Getenv("STUDY_DEV") != "false" || !https || !dnsName.MatchString(host) || strings.HasSuffix(host, ".localhost") {
			return nil, errors.New("production authentication requires STUDY_DEV=false and an HTTPS DNS origin")
		}
		from := os.Getenv("STUDY_MAIL_FROM")
		if from != "login@"+host {
			return nil, errors.New("STUDY_MAIL_FROM must be login at the STUDY_ORIGIN host")
		}
		sender, err = auth.PostfixMail(from)
		login.ProductionRunner = os.Getenv("STUDY_PRODUCTION_RUNNER") == "true"
	}
	if err != nil {
		return nil, err
	}
	if login.ProductionRunner || (login.Dev && socket != "") {
		client, err := runnerclient.New(socket)
		if err != nil {
			return nil, errors.New("runner requires an absolute STUDY_RUNNER_SOCKET path")
		}
		login.RunJob = client.RunJob
		login.Run = client.Run
		login.RunCalculator = client.RunCalculator
	}
	return sender, nil
}
