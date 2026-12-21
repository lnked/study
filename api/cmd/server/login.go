package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/httpapi"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runnerclient"
)

func configureLogin(catalog course.Course) (httpapi.Login, error) {
	login := httpapi.Login{TelegramBot: os.Getenv("STUDY_TELEGRAM_BOT"), AdminEmail: os.Getenv("STUDY_ADMIN_EMAIL"), Origin: os.Getenv("STUDY_ORIGIN"), Dev: os.Getenv("STUDY_DEV") == "true"}
	login.TelegramID, _ = strconv.ParseInt(os.Getenv("STUDY_TELEGRAM_BOT_ID"), 10, 64)
	dsn := os.Getenv("STUDY_DATABASE_URL")
	if dsn == "" {
		if login.Origin == "" {
			login.Origin = "http://127.0.0.1:5191"
		}
		return login, nil
	}
	if !localOrigin(login.Origin) || !login.Dev {
		return login, errors.New("local authentication requires STUDY_DEV=true and loopback STUDY_ORIGIN")
	}
	var err error
	var sender auth.Sender
	if login.Dev {
		if socket := os.Getenv("STUDY_RUNNER_SOCKET"); socket != "" {
			client, err := runnerclient.New(socket)
			if err != nil {
				return login, err
			}
			login.RunJob = client.RunJob
			login.Run = client.Run
			login.RunCalculator = client.RunCalculator
		}
		sender, err = auth.LocalMail(os.Getenv("STUDY_SMTP_ADDR"))
		if err != nil {
			return login, err
		}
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
