package main

import (
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/httpapi"
)

func TestLocalOrigin(t *testing.T) {
	for _, s := range []string{"http://127.0.0.1:5191", "https://localhost", "http://[::1]:8080"} {
		if !localOrigin(s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"https://learn.example.org", "https://localhost.example.org", "http://localhost/", "https://user@localhost", "http://localhost?q=1", "file://localhost", ""} {
		if localOrigin(s) {
			t.Error(s)
		}
	}
}

func TestProductionTransport(t *testing.T) {
	const origin = "https://stydy-go.online"
	t.Setenv("STUDY_DEV", "false")
	t.Setenv("STUDY_MAIL_FROM", "login@stydy-go.online")
	t.Setenv("STUDY_ADMIN_EMAIL", "admin@example.test")
	t.Setenv("STUDY_TELEGRAM_BOT", "bot")
	t.Setenv("STUDY_TELEGRAM_BOT_ID", "42")
	t.Setenv("STUDY_SMTP_ADDR", "other.example.test:25")
	t.Setenv("STUDY_RUNNER_SOCKET", "/run/study/runner.sock")
	for _, flag := range []string{"", "false", "1", "true"} {
		t.Setenv("STUDY_PRODUCTION_RUNNER", flag)
		login := httpapi.Login{Origin: origin}
		send, err := configureTransport(&login)
		if err != nil || send == nil || login.Dev || login.AdminEmail != "" || login.TelegramID != 0 || login.TelegramBot != "" {
			t.Fatal("unexpected production configuration", err)
		}
		want := flag == "true"
		if login.ProductionRunner != want || (login.Run != nil) != want || (login.RunJob != nil) != want || (login.RunCalculator != nil) != want {
			t.Errorf("runner incorrectly configured for %q", flag)
		}
	}
	for _, tc := range []struct{ key, value string }{
		{"STUDY_DEV", ""}, {"STUDY_DEV", "invalid"},
		{"STUDY_MAIL_FROM", ""}, {"STUDY_MAIL_FROM", "login@other.test"},
		{"STUDY_RUNNER_SOCKET", ""}, {"STUDY_RUNNER_SOCKET", "relative.sock"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv("STUDY_PRODUCTION_RUNNER", "true")
			t.Setenv(tc.key, tc.value)
			if _, err := configureTransport(&httpapi.Login{Origin: origin}); err == nil {
				t.Fatal("accepted invalid configuration")
			}
		})
	}
	for _, bad := range []string{"", "http://stydy-go.online", origin + "/", origin + "?q", origin + "#", origin + ":443", "https://127.0.0.1", "https://[::1]", "https://private.localhost", "https://localhost", "https://user@stydy-go.online", "https://bad-.test"} {
		t.Setenv("STUDY_MAIL_FROM", "login@"+strings.TrimPrefix(bad, "https://"))
		if _, err := configureTransport(&httpapi.Login{Origin: bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestLoginModes(t *testing.T) {
	t.Setenv("STUDY_DEV", "true")
	t.Setenv("STUDY_SMTP_ADDR", "127.0.0.1:10291")
	t.Setenv("STUDY_RUNNER_SOCKET", "/run/study/runner.sock")
	local := httpapi.Login{Dev: true, Origin: "http://localhost:5191"}
	if send, err := configureTransport(&local); err != nil || send == nil || local.RunJob == nil {
		t.Fatal("development mode unavailable", err)
	}
	t.Setenv("STUDY_ORIGIN", "https://stydy-go.online")
	t.Setenv("STUDY_DATABASE_URL", "postgres://127.0.0.1:1/study")
	t.Setenv("STUDY_AUTH_SECRET", "")
	t.Setenv("STUDY_MAIL_FROM", "login@stydy-go.online")
	t.Setenv("STUDY_PRODUCTION_RUNNER", "true")
	catalog := course.Catalog()
	if _, err := configureTransport(&httpapi.Login{Dev: true, Origin: "https://stydy-go.online"}); err == nil {
		t.Fatal("allowed development on public origin")
	}
	t.Setenv("STUDY_DEV", "false")
	if _, err := configureLogin(catalog); err == nil {
		t.Fatal("allowed missing secret")
	}
	t.Setenv("STUDY_DATABASE_URL", "")
	guest, err := configureLogin(catalog)
	if err != nil || guest.Service != nil || guest.Progress != nil || guest.ProductionRunner || guest.RunJob != nil {
		t.Fatal("guest rollback failed", err)
	}
}
